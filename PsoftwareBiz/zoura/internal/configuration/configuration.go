// Copyright © 2024 The Author (dropout/dropout1337)
// Licensed under the terms in the LICENSE file found in the root directory.
// For licensing inquiries: floralleafs@gmail.com

package configuration

import (
	"github.com/pelletier/go-toml"
	"log"
)

type Config struct {
	Proxy struct {
		Database    int    `toml:"database"`
		BindAddress string `toml:"bind_address"`
		NullRoute   bool   `toml:"null_route"`
		Protocols   struct {
			HTTP   bool `toml:"http"`
			Socks5 bool `toml:"socks5"`
		} `toml:"protocols"`
		Networks struct {
			Ipv4 bool `toml:"ipv4"`
			Ipv6 bool `toml:"ipv6"`
		} `toml:"networks"`
	} `toml:"proxy"`
	Network struct {
		Ipv4 struct {
			Subnets []string `toml:"subnets"`
		} `toml:"ipv4"`
		Ipv6 struct {
			Subnets []string `toml:"subnets"`
		} `toml:"ipv6"`
	} `toml:"network"`
	Upstreams struct {
		Enabled bool   `toml:"enabled"`
		File    string `toml:"file"`
		Chance  int    `toml:"chance"`
	} `toml:"upstreams"`
	Redis struct {
		Host     string `toml:"host"`
		Password string `toml:"password"`
	} `toml:"redis"`
}

var Cfg Config

func init() {
	tree, err := toml.LoadFile("config.toml")
	if err != nil {
		log.Fatalf("Failed to load configuration file: %s", err)
		return
	}

	err = tree.Unmarshal(&Cfg)
	if err != nil {
		log.Fatalf("Failed to unmarshal configuration file: %s", err)
		return
	}
}
