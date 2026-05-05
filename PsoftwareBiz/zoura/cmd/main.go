// Copyright © 2024 The Author (dropout/dropout1337)
// Licensed under the terms in the LICENSE file found in the root directory.
// For licensing inquiries: floralleafs@gmail.com

package main

import (
	"fmt"
	"math/big"
	"net"
	"net/http"
	_ "net/http/pprof"
	"os"
	"os/signal"
	"runtime"
	"strings"
	"syscall"
	"zorua/internal/configuration"
	"zorua/internal/handler"
	"zorua/internal/utils"
	"zorua/pkg/logging"
)

const VERSION = "0.1.0a"

func init() {
	
}

func main() {
	logging.Logger.Info("Starting zorua.win", "version", VERSION)

	go startProxy()
	go startPprof()

	s := make(chan os.Signal, 1)
	signal.Notify(s, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, os.Interrupt)
	<-s
}

func startProxy() {
	var (
		ipv4Size = big.NewInt(0)
		ipv6Size = big.NewInt(0)
	)

	for _, ip := range configuration.Cfg.Network.Ipv4.Subnets {
		size := utils.CalculateIPSize(ip)
		ipv4Size.Add(ipv4Size, size)
	}

	for _, ip := range configuration.Cfg.Network.Ipv6.Subnets {
		size := utils.CalculateIPSize(ip)
		ipv6Size.Add(ipv4Size, size)
	}

	listener, err := net.Listen("tcp", configuration.Cfg.Proxy.BindAddress)
	if err != nil {
		logging.Logger.Fatal("Failed to start proxy server.",
			"error", err,
		)
		os.Exit(0)
	}

	logging.Logger.Info("Successfully started proxy server.",
		"addr", configuration.Cfg.Proxy.BindAddress,
		"config", strings.Join([]string{
			fmt.Sprintf("nullroute: %v", configuration.Cfg.Proxy.NullRoute),
			fmt.Sprintf("ipv4: %v", configuration.Cfg.Proxy.Networks.Ipv4),
			fmt.Sprintf("ipv6: %v", configuration.Cfg.Proxy.Networks.Ipv6),
			fmt.Sprintf("socks5: %v", configuration.Cfg.Proxy.Protocols.Socks5),
			fmt.Sprintf("http: %v", configuration.Cfg.Proxy.Protocols.HTTP),
		}, "\n"),
		"pools", strings.Join([]string{
			fmt.Sprintf("ipv4: %v", ipv4Size.String()),
			fmt.Sprintf("ipv6: %v", ipv6Size.String()),
		}, "\n"),
	)

	println()

	for {
		conn, err := listener.Accept()
		if err != nil {
			continue
		}

		go handler.HandleConn(conn)
	}
}

func startPprof() {
	runtime.SetMutexProfileFraction(1)
	runtime.SetBlockProfileRate(1)

	go func() {
		logging.Logger.Info("Starting pprof server.", "addr", "127.0.0.1:6060")
		if err := http.ListenAndServe("127.0.0.1:6060", nil); err != nil {
			logging.Logger.Error("Failed to start pprof server.",
				"error", err,
			)
		}
	}()
}
