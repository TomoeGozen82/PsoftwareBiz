// Copyright © 2024 The Author (dropout/dropout1337)
// Licensed under the terms in the LICENSE file found in the root directory.
// For licensing inquiries: floralleafs@gmail.com

package socks5

import (
	"bufio"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"golang.org/x/sync/errgroup"
	"io"
	"math/rand"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"zorua/internal/algorithm"
	"zorua/internal/configuration"
	"zorua/internal/store"
	"zorua/internal/upstreams"
	"zorua/internal/utils"
	"zorua/pkg/freebind"
)

func (c *Connection) handleSocks5(conn net.Conn, bufConn *bufio.Reader) error {
	err := c.socks5Authenticate(conn, bufConn)
	if err != nil {
		return err
	}

	header := []byte{0, 0, 0}
	if _, err := io.ReadAtLeast(bufConn, header, 3); err != nil {
		return Socks5InvalidCommand
	} else if header[0] != socks5version {
		return Socks5UnsupportedCommandVersion
	}

	dest, err := readAddrSpec(bufConn)
	if err != nil {
		return err
	}

	return c.socks5HandleRequest(header[1], dest, bufConn, conn)
}

func (c *Connection) socks5Authenticate(conn io.Writer, bufConn io.Reader) error {
	c.ip = strings.Split(conn.(net.Conn).RemoteAddr().String(), ":")[0]
	_, err := readMethods(bufConn)
	if err != nil {
		return Socks5InvalidAuthenticationMethod
	}

	//if configuration.Cfg.Proxy.NoAuth && methods[0] == noAuth {
	//	if _, err := conn.Write([]byte{socks5version, noAuth}); err != nil {
	//		return Socks5InternalServerError
	//	}
	//
	//	return nil
	//}

	if _, err := conn.Write([]byte{socks5version, userPassAuth}); err != nil {
		return Socks5InternalServerError
	}

	header := []byte{0, 0}
	if _, err := io.ReadAtLeast(bufConn, header, 2); err != nil {
		return Socks5InternalServerError
	}

	if header[0] != userAuthVersion {
		return Socks5InvalidAuthenticationHeader
	}

	userLen := int(header[1])
	username := make([]byte, userLen)
	if _, err := io.ReadAtLeast(bufConn, username, userLen); err != nil {
		return Socks5FailedToReadAuthentication
	}

	if _, err := bufConn.Read(header[:1]); err != nil {
		return Socks5FailedToReadAuthentication
	}

	passLen := int(header[0])
	password := make([]byte, passLen)
	if _, err := io.ReadAtLeast(bufConn, password, passLen); err != nil {
		return Socks5FailedToReadAuthentication
	}

	usernameParsed, arguments := utils.ParseUsername(string(username))
	c.arguments = arguments

	result, err := db.Get(usernameParsed)
	if err != nil {
		return Socks5FailedToReadAuthentication
	}

	if result.Password != string(password) {
		return Socks5FailedToReadAuthentication
	} else if result.ExpiresAt != 0 && result.ExpiresAt < time.Now().Unix() {
		return Socks5FailedToReadAuthentication
	} else if result.BandwidthTotal != 0 && result.BandwidthUsed >= result.BandwidthTotal {
		return Socks5FailedToReadAuthentication
	}

	c.username = string(usernameParsed)
	c.user = result

	if _, err := conn.Write([]byte{userAuthVersion, authSuccess}); err != nil {
		return Socks5InternalServerError
	}

	return nil
}

func (c *Connection) socks5HandleRequest(command uint8, dest *addrSpec, bufConn io.Reader, conn net.Conn) error {
	ctx := context.Background()

	var dstHost string
	if dest.fqdn != "" {
		dstHost = dest.fqdn
	} else {
		dstHost = dest.ip.String()
	}

	if c.user.Concurrency != 0 {
		pool := store.GetConcurrencyPool(c.username, c.user.Concurrency)
		pool.Wait()
		defer pool.Done()
	}

	switch command {
	case connectCommand:
		return c.socks5HandleConnect(ctx, conn, bufConn, dstHost, dest.port)
	default:
		if err := sendReply(conn, commandNotSupported, nil); err != nil {
			return Socks5CommandNotSupported
		}

		return Socks5CommandNotSupported
	}
}

func (c *Connection) getDial() func(context.Context, string, string) (net.Conn, error) {
	if configuration.Cfg.Proxy.NullRoute {
		return func(ctx context.Context, _, addr string) (net.Conn, error) {
			var network string
			switch c.user.Network {
			case "v4":
				network = "tcp4"
			case "v6":
				network = "tcp6"
			}

			dialer := net.Dialer{}
			return dialer.Dial(network, addr)
		}
	}

	return func(ctx context.Context, _, addr string) (net.Conn, error) {
		var (
			algo    *algorithm.Algorithm
			network string
		)

		switch c.user.Network {
		case "v4":
			algo = algo4
			network = "tcp4"
		case "v6":
			algo = algo6
			network = "tcp6"
		}

		if algo == nil {
			return nil, fmt.Errorf("invalid network type: %s", c.user.Network)
		}

		if c.user.Network != "v6" {
			if modifiedNetwork, ok := c.arguments["type"]; ok {
				switch modifiedNetwork {
				case "v4":
					algo = algo4
					network = "tcp4"
				case "v6":
					algo = algo6
					network = "tcp6"
				}
			}
		}

		ip, err := algo.IP()
		if err != nil {
			return nil, err
		}

		if sessionId, ok := c.arguments["session"]; ok {
			ip, err = algo.IP(sessionId)
			if err != nil {
				return nil, err
			}
		}

		dialer := net.Dialer{
			LocalAddr: &net.TCPAddr{
				IP: *ip,
			},
			Control: freebind.ControlFreeBind,
		}

		return dialer.Dial(network, addr)
	}
}

func (c *Connection) socks5HandleConnect(ctx context.Context, conn net.Conn, bufConn io.Reader, host string, port int) error {
	dial := c.getDial()

	var (
		target net.Conn
		err    error
	)

	var network string
	switch c.user.Network {
	case "v4":
		network = "tcp4"
	case "v6":
		network = "tcp6"
	}

	if c.user.Network != "v6" {
		if modifiedNetwork, ok := c.arguments["type"]; ok {
			switch modifiedNetwork {
			case "v4":
				network = "tcp4"
			case "v6":
				network = "tcp6"
			}
		}
	}

	if rand.Intn(100) < configuration.Cfg.Upstreams.Chance && len(upstreams.Proxies) != 0 && configuration.Cfg.Upstreams.Enabled && network != "tcp6" {
		var proxy string
		if sessionId, ok := c.arguments["session"]; ok {
			idx := utils.StringToInt(sessionId, len(upstreams.Proxies))
			proxy = upstreams.Proxies[idx]
		} else {
			proxy = upstreams.Proxies[rand.Intn(len(upstreams.Proxies))]
		}

		proxyParsed, err := url.Parse(fmt.Sprintf("http://%s", proxy))
		if err != nil {
			return Socks5FailedToEstablishConnection
		}

		target, err = net.Dial("tcp", proxyParsed.Host)
		if err != nil {
			return Socks5FailedToEstablishConnection
		}
		defer target.Close()

		basicAuth := base64.StdEncoding.EncodeToString([]byte(proxyParsed.User.String()))
		connectRequest := fmt.Sprintf("CONNECT %v HTTP/1.1\r\nProxy-Authorization: Basic %s\r\n\r\n", net.JoinHostPort(host, strconv.Itoa(port)), basicAuth)
		if _, err = target.Write([]byte(connectRequest)); err != nil {
			return Socks5FailedToEstablishConnection
		}

		br := bufio.NewReader(target)
		proxyResponse, err := http.ReadResponse(br, &http.Request{Method: "CONNECT"})
		if err != nil {
			return Socks5FailedToEstablishConnection
		} else if proxyResponse.StatusCode != 200 {
			return Socks5FailedToEstablishConnection
		}
	} else {
		target, err = dial(ctx, "tcp", net.JoinHostPort(host, strconv.Itoa(port)))
		if err != nil {
			msg := err.Error()
			resp := hostUnreachable

			if strings.Contains(msg, "refused") {
				resp = connectionRefused
			} else if strings.Contains(msg, "network is unreachable") {
				resp = networkUnreachable
			}

			if err := sendReply(conn, resp, nil); err != nil {
				return Socks5FailedToEstablishConnection
			}

			return Socks5FailedToEstablishConnection
		}
		defer target.Close()
	}

	local := target.LocalAddr().(*net.TCPAddr)
	bind := addrSpec{ip: local.IP, port: local.Port}
	if err := sendReply(conn, successReply, &bind); err != nil {
		return Socks5InternalServerError
	}

	var outgoingBytes, incomingBytes int64
	var outgoingErr, incomingErr error

	g := new(errgroup.Group)

	g.Go(func() error {
		outgoingBytes, outgoingErr = io.Copy(target, bufConn)
		return outgoingErr
	})

	g.Go(func() error {
		incomingBytes, incomingErr = io.Copy(conn, target)
		return incomingErr
	})

	if err := g.Wait(); err != nil {
		var opErr *net.OpError
		if errors.As(err, &opErr) {
			if opErr.Err.Error() == "read: connection reset by peer" ||
				opErr.Err.Error() == "write: broken pipe" {
				err = nil
			}
		}

		if err != nil {
			return Socks5FailedCopy
		}
	}

	totalBytes := outgoingBytes + incomingBytes
	store.IncreaseBandwidth(c.username, totalBytes)

	return nil
}

func (c *Connection) socks5HandleBind(ctx context.Context, conn net.Conn, bufConn io.Reader, host string, port int) error {
	if err := sendReply(conn, commandNotSupported, nil); err != nil {
		return Socks5CommandNotSupported
	}

	return nil
}

//func (c *Connection) socks5HandleAssociate(ctx context.Context, conn net.Conn, bufConn io.Reader, host string, port int) error {
//	if err := sendReply(conn, commandNotSupported, nil); err != nil {
//		return Socks5CommandNotSupported
//	}
//
//	return nil
//}

func readMethods(r io.Reader) ([]byte, error) {
	header := []byte{0}
	if _, err := r.Read(header); err != nil {
		return nil, err
	}

	numMethods := int(header[0])
	methods := make([]byte, numMethods)

	_, err := io.ReadAtLeast(r, methods, numMethods)
	return methods, err
}

func readAddrSpec(r io.Reader) (*addrSpec, error) {
	d := &addrSpec{}

	addrType := []byte{0}
	if _, err := r.Read(addrType); err != nil {
		return nil, Socks5UnsupportedAddressType
	}

	switch addrType[0] {
	case ipv4address:
		addr := make([]byte, 4)

		if _, err := io.ReadAtLeast(r, addr, len(addr)); err != nil {
			return nil, Socks5UnsupportedAddressType
		}

		d.ip = net.IP(addr)
	case ipv6address:
		addr := make([]byte, 16)

		if _, err := io.ReadAtLeast(r, addr, len(addr)); err != nil {
			return nil, Socks5UnsupportedAddressType
		}

		d.ip = net.IP(addr)
	case fqdnAddress:
		if _, err := r.Read(addrType); err != nil {
			return nil, Socks5UnsupportedAddressType
		}

		addrLen := int(addrType[0])
		fqdn := make([]byte, addrLen)

		if _, err := io.ReadAtLeast(r, fqdn, addrLen); err != nil {
			return nil, Socks5UnsupportedAddressType
		}

		d.fqdn = string(fqdn)
	default:
		return nil, Socks5UnsupportedAddressType
	}

	port := []byte{0, 0}
	if _, err := io.ReadAtLeast(r, port, 2); err != nil {
		return nil, Socks5UnsupportedAddressType
	}

	d.port = (int(port[0]) << 8) | int(port[1])

	return d, nil
}

func sendReply(w io.Writer, resp uint8, addr *addrSpec) error {
	var addrType uint8
	var addrBody []byte
	var addrPort uint16

	switch {
	case addr == nil:
		addrType = ipv4address
		addrBody = []byte{0, 0, 0, 0}
		addrPort = 0
	case addr.fqdn != "":
		addrType = fqdnAddress
		addrBody = append([]byte{byte(len(addr.fqdn))}, addr.fqdn...)
		addrPort = uint16(addr.port)
	case addr.ip.To4() != nil:
		addrType = ipv4address
		addrBody = []byte(addr.ip.To4())
		addrPort = uint16(addr.port)
	case addr.ip.To16() != nil:
		addrType = ipv6address
		addrBody = []byte(addr.ip.To16())
		addrPort = uint16(addr.port)
	default:
		return fmt.Errorf("failed to format address: %v", addr)
	}

	msg := make([]byte, 6+len(addrBody))
	msg[0] = socks5version
	msg[1] = resp
	msg[2] = 0
	msg[3] = addrType
	copy(msg[4:], addrBody)
	msg[4+len(addrBody)] = byte(addrPort >> 8)
	msg[4+len(addrBody)+1] = byte(addrPort & 0xff)

	_, err := w.Write(msg)
	return err
}
