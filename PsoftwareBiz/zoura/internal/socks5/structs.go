// Copyright © 2024 The Author (dropout/dropout1337)
// Licensed under the terms in the LICENSE file found in the root directory.
// For licensing inquiries: floralleafs@gmail.com

package socks5

import (
	"net"
	"zorua/internal/database"
)

const (
	socks4version uint8 = 4
	socks5version       = 5

	noAcceptable          = uint8(255)
	noAuth          uint8 = 0
	userPassAuth    uint8 = 2
	userAuthVersion uint8 = 1
	authSuccess     uint8 = 0
	authFailure     uint8 = 1

	ipv4address uint8 = 1
	ipv6address uint8 = 4
	fqdnAddress uint8 = 3

	connectCommand   uint8 = 1
	bindCommand      uint8 = 2
	associateCommand uint8 = 3
)

const (
	successReply uint8 = iota
	networkUnreachable
	hostUnreachable
	connectionRefused
	commandNotSupported
)

type Connection struct {
	ip        string
	username  string
	user      *database.User
	arguments map[string]string
}

type closeWriter interface {
	CloseWrite() error
}

type addrSpec struct {
	fqdn string
	ip   net.IP
	port int
}
