// Copyright © 2024 The Author (dropout/dropout1337)
// Licensed under the terms in the LICENSE file found in the root directory.
// For licensing inquiries: floralleafs@gmail.com

package http

import (
	"bufio"
	"errors"
	"net"
	"net/http"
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
	connection := &Connection{}

	err := connection.handleHttp(conn, bufCon)
	switch {
	case errors.Is(err, HttpInternalServerError):
		writeError(conn, http.StatusInternalServerError, err.Error())
	case errors.Is(err, HttpBadRequest):
		writeError(conn, http.StatusBadRequest, err.Error())
	case errors.Is(err, HttpBlacklistedHost):
		writeError(conn, http.StatusForbidden, err.Error())
	case errors.Is(err, HttpUnauthorized):
		writeError(conn, http.StatusUnauthorized, err.Error())
	}

	return err
}

func writeError(conn net.Conn, status int, error string) {
	response := http.Response{
		StatusCode: status,
		Status:     http.StatusText(status),
	}

	response.Proto = "HTTP/1.1"
	response.ProtoMajor = 1
	response.ProtoMinor = 1

	response.Header = make(http.Header)
	response.Header.Set("Connection", "close")
	response.Header.Set("Content-Length", "0")
	response.Header.Set("X-Server-Error", error)

	response.ContentLength = 0
	response.Close = true

	response.Write(conn)
}
