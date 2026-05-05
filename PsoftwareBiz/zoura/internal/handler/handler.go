// Copyright © 2024 The Author (dropout/dropout1337)
// Licensed under the terms in the LICENSE file found in the root directory.
// For licensing inquiries: floralleafs@gmail.com

package handler

import (
	"bufio"
	"fmt"
	"net"
	"zorua/internal/http"
	"zorua/internal/socks5"
)

func HandleConn(conn net.Conn) error {
	defer conn.Close()

	bufConn := bufio.NewReader(conn)
	firstByte, err := bufConn.Peek(1)
	if err != nil {
		return fmt.Errorf("error peeking first byte: %v", err)
	}

	if firstByte[0] == 0x05 {
		//return fmt.Errorf("socks5 is not supported")
		return socks5.HandleConn(conn, bufConn)
	} else if firstByte[0] == 0x04 {
		return fmt.Errorf("socks4 is not supported")
	} else {
		return http.HandleConn(conn, bufConn)
	}
}
