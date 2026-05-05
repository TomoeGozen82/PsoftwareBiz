// Copyright © 2024 The Author (dropout/dropout1337)
// Licensed under the terms in the LICENSE file found in the root directory.
// For licensing inquiries: floralleafs@gmail.com

package http

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	"math/rand"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"zorua/internal/algorithm"
	"zorua/internal/cloudflare"
	"zorua/internal/configuration"
	"zorua/internal/resolver"
	"zorua/internal/store"
	"zorua/internal/upstreams"
	"zorua/internal/utils"
	"zorua/pkg/freebind"
)

func (c *Connection) handleHttp(conn net.Conn, bufConn *bufio.Reader) error {
	c.ip = strings.Split(conn.RemoteAddr().String(), ":")[0]

	for {
		request, err := http.ReadRequest(bufConn)
		if err != nil {
			return errors.Join(err, HttpBadRequest)
		}
		c.req = request

		if err := c.httpAuthenticate(); err != nil {
			if errors.Is(err, HttpAuthenticationRequired) {
				response := http.Response{
					StatusCode: 407,
					Status:     http.StatusText(407),
					Body:       ioutil.NopCloser(strings.NewReader("Proxy Authentication Required")),
				}

				response.Proto = "HTTP/1.1"
				response.ProtoMajor = 1
				response.ProtoMinor = 1

				response.Header = make(http.Header)
				response.Header.Set("Proxy-Authenticate", "Basic realm=\"\"")
				response.Header.Set("Hello-Dear-Sir", "Buy the proxies maybe? <3")
				response.ContentLength = int64(len("Proxy Authentication Required"))
				if err := response.Write(conn); err != nil {
					return errors.Join(err, HttpInternalServerError)
				}

				return nil
			}

			return err
		} else {
			break
		}
	}

	return c.httpHandleRequest(conn)
}

func (c *Connection) httpAuthenticate() error {
	var (
		proxyAuthorization = c.req.Header.Get("Proxy-Authorization")
		basicAuth          string
	)

	if proxyAuthorization == "" {
		return HttpAuthenticationRequired
	} else if !strings.HasPrefix(proxyAuthorization, "Basic") {
		return HttpAuthenticationRequired
	}

	basicAuth = proxyAuthorization[len("Basic "):]

	decoded, err := base64.StdEncoding.DecodeString(basicAuth)
	if err != nil {
		return errors.Join(err, HttpBadRequest)
	}

	credentials := strings.Split(string(decoded), ":")
	if len(credentials) != 2 {
		return HttpAuthenticationRequired
	}

	username, arguments := utils.ParseUsername(credentials[0])
	c.arguments = arguments

	result, err := db.Get(username)
	if err != nil {
		return HttpAuthenticationRequired
	}

	if result.Password != credentials[1] {
		return HttpAuthenticationRequired
	} else if result.ExpiresAt != 0 && result.ExpiresAt < time.Now().Unix() {
		return HttpAuthenticationRequired
	} else if result.BandwidthTotal != 0 && result.BandwidthUsed >= result.BandwidthTotal {
		return HttpAuthenticationRequired
	}

	c.username = username
	c.user = result

	return nil
}

func (c *Connection) httpHandleRequest(conn net.Conn) error {
	c.req.Header.Del("Proxy-Connection")
	c.req.Header.Del("Proxy-Authenticate")
	c.req.Header.Del("Proxy-Authorization")

	if c.req.Header.Get("Connection") == "close" {
		c.req.Close = false
	}

	if c.user.Concurrency != 0 {
		pool := store.GetConcurrencyPool(c.username, c.user.Concurrency)
		pool.Wait()
		defer pool.Done()
	}

	c.resolveAddress()

	switch c.req.Method {
	case "CONNECT":
		return c.httpHandleConnect(conn)
	default:
		return c.httpHandleHttp(conn)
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

			if sessionDuration, ok := c.arguments["duration"]; ok {
				sessionDurationInt, err := strconv.Atoi(sessionDuration)
				if err != nil {
					return nil, errors.New("invalid session duration")
				}

				if entry, found := sessions.Load(sessionId); found {
					cached := entry.(cachedSession)
					if cached.expires.Before(time.Now()) {
						ip, err = algo.IP()
						if err != nil {
							return nil, err
						}

						sessions.Delete(sessionId)
						sessions.Store(sessionId, cachedSession{
							ip:      ip,
							expires: time.Now().Add(time.Duration(sessionDurationInt) * time.Second),
						})
					} else {
						ip = cached.ip
					}
				} else {
					sessions.Store(sessionId, cachedSession{
						ip:      ip,
						expires: time.Now().Add(time.Duration(sessionDurationInt) * time.Second),
					})
				}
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

func (c *Connection) resolveAddress() {
	var (
		domain string
		port   string
	)

	if idx := strings.IndexByte(c.req.Host, ':'); idx != -1 {
		domain = c.req.Host[:idx]
		port = c.req.Host[idx+1:]
	}

	if c.user.Network == "v4" {
		resolvedIps, err := resolver.DefaultResolver.LookupIP(domain)
		if err != nil || len(resolvedIps) == 0 {
			return
		}

		var resolvedIP net.IP
		for _, ip := range resolvedIps {
			if ip.To4() != nil {
				resolvedIP = ip
				break
			}
		}

		if resolvedIP == nil {
			return
		}

		c.req.Host = resolvedIP.String() + ":" + port
		return
	}

	resolved, err := cloudflare.DefaultResolver.Resolve(domain)
	if err != nil {
		return
	}

	c.req.Host = resolved + ":" + port
}

func (c *Connection) httpHandleHttp(conn net.Conn) error {
	defer conn.Close()
	c.req.RequestURI = ""

	requestBody, err := httputil.DumpRequestOut(c.req, true)
	if err != nil {
		return errors.Join(err, HttpInternalServerError)
	}
	requestSize := int64(len(requestBody))

	client := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true,
			},
			DialContext: c.getDial(),
		},
	}

	resp, err := client.Do(c.req)
	if err != nil {
		return errors.Join(err, HttpInternalServerError)
	}
	defer resp.Body.Close()

	if err := resp.Write(conn); err != nil {
		return errors.Join(err, HttpInternalServerError)
	}

	written, _ := io.Copy(conn, resp.Body)

	totalBandwidth := requestSize + written
	store.IncreaseBandwidth(c.username, totalBandwidth)
	return nil
}

var bufPool = &sync.Pool{
	New: func() interface{} {
		return make([]byte, 32*1024)
	},
}

func (c *Connection) httpHandleConnect(conn net.Conn) error {
	defer conn.Close()
	dial := c.getDial()

	var target net.Conn
	var err error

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
		//var proxy string
		//if sessionId, ok := c.arguments["session"]; ok {
		//	idx := utils.StringToInt(sessionId, len(upstreams.Proxies))
		//	proxy = upstreams.Proxies[idx]
		//} else {
		//	proxy = upstreams.Proxies[rand.Intn(len(upstreams.Proxies))]
		//}

		proxy := upstreams.Proxies[rand.Intn(len(upstreams.Proxies))]
		if sessionId, ok := c.arguments["session"]; ok {
			parts := strings.Split(proxy, "@")
			userParts := strings.Split(parts[0], ":")
			userParts[0] = userParts[0] + "-session-" + sessionId
			proxy = strings.Join(userParts, ":") + "@" + parts[1]
		}

		fmt.Println(proxy)

		proxyParsed, err := url.Parse(fmt.Sprintf("http://%s", proxy))
		if err != nil {
			return errors.Join(err, HttpInternalServerError)
		}

		target, err = net.Dial("tcp", proxyParsed.Host)
		if err != nil {
			return errors.Join(err, HttpInternalServerError)
		}
		defer target.Close()

		basicAuth := base64.StdEncoding.EncodeToString([]byte(proxyParsed.User.String()))
		connectRequest := fmt.Sprintf("CONNECT %v HTTP/1.1\r\nHost: %v\r\nProxy-Authorization: Basic %s\r\n\r\n", c.req.Host, c.req.Host, basicAuth)
		if _, err = target.Write([]byte(connectRequest)); err != nil {
			return errors.Join(err, HttpInternalServerError)
		}

		br := bufio.NewReader(target)
		proxyResponse, err := http.ReadResponse(br, &http.Request{Method: "CONNECT"})
		if err != nil {
			return errors.Join(err, HttpInternalServerError)
		} else if proxyResponse.StatusCode != 200 {
			return errors.Join(err, HttpInternalServerError)
		}
	} else {
		target, err = dial(context.Background(), "tcp", c.req.Host)
		if err != nil {
			return errors.Join(err, HttpInternalServerError)
		} else if target == nil {
			return errors.Join(fmt.Errorf("dial target nil"), HttpInternalServerError)
		}
		defer target.Close()
	}

	if _, err := conn.Write([]byte("HTTP/1.1 200 OK\r\n\r\n")); err != nil {
		return err
	}
	done := make(chan error, 2)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	bypassDeadline := func() bool {
		if slices.Contains(Sagebot_Whitelist, strings.Split(c.req.Host, ":")[1]) {
			return true
		}

		return false
	}

	var totalBytes int64

	copyD := func(dst, src net.Conn) {
		buf := bufPool.Get().([]byte)
		defer bufPool.Put(buf)

		for {
			select {
			case <-ctx.Done():
				done <- ctx.Err()
				return
			default:
				if !bypassDeadline() {
					src.SetReadDeadline(time.Now().Add(30 * time.Second))
				}
				n, err := src.Read(buf)
				if n > 0 {
					if !bypassDeadline() {
						dst.SetWriteDeadline(time.Now().Add(30 * time.Second))
					}
					if _, werr := dst.Write(buf[:n]); werr != nil {
						done <- werr
						return
					}
					atomic.AddInt64(&totalBytes, int64(n))
				}
				if err != nil {
					done <- err
					return
				}
			}
		}
	}

	//copyD := func(dst, src net.Conn) {
	//	written, err := zerocopy.CopyZeroCopy(dst.(*net.TCPConn), src.(*net.TCPConn))
	//	if err != nil {
	//		done <- err
	//		return
	//	}
	//
	//	atomic.AddInt64(&totalBytes, written)
	//}

	go copyD(target, conn)
	go copyD(conn, target)

	err = <-done
	cancel()
	<-done

	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, context.Canceled) {
		return err
	}

	store.IncreaseBandwidth(c.username, atomic.LoadInt64(&totalBytes))
	return nil
}
