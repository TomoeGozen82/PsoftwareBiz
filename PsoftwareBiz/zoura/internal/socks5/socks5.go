// Copyright © 2024 The Author (dropout/dropout1337)
// Licensed under the terms in the LICENSE file found in the root directory.
// For licensing inquiries: floralleafs@gmail.com

package socks5

import (
	"bufio"
	"io"
	"net"
	"zorua/internal/algorithm"
	"zorua/internal/configuration"
	"zorua/internal/database"
)

var (
	db       = database.New(configuration.Cfg.Redis.Host, configuration.Cfg.Redis.Password, configuration.Cfg.Proxy.Database)
	algo4, _ = algorithm.New(configuration.Cfg.Network.Ipv4.Subnets)
	algo6, _ = algorithm.New(configuration.Cfg.Network.Ipv6.Subnets)
)

func HandleConn(conn net.Conn, bufCon *bufio.Reader) error {
	version := make([]byte, 1)
	if _, err := io.ReadFull(bufCon, version); err != nil {
		return Socks5InvalidVersion
	}

	connection := &Connection{}

	switch version[0] {
	case socks4version:
		return Socks5InvalidVersion
	case socks5version:
		if err := connection.handleSocks5(conn, bufCon); err != nil {
			return err
		}

		return nil
	default:
		return Socks5InvalidVersion
	}
}
