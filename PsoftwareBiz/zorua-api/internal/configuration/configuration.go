package configuration

import (
	"github.com/pelletier/go-toml"
	"zorua-api/pkg/logging"
)

type Config struct {
	Server struct {
		BindAddress   string `toml:"bind_address"`
		Authorization string `toml:"authorization"`
	} `toml:"server"`
	Redis struct {
		Host     string `toml:"host"`
		Password string `toml:"password"`
		Db       int    `toml:"db"`
	} `toml:"redis"`
}

var Cfg Config

func init() {
	tree, err := toml.LoadFile("config.toml")
	if err != nil {
		logging.Logger.Fatalf("Failed to load configuration file: %s", err)
		return
	}

	err = tree.Unmarshal(&Cfg)
	if err != nil {
		logging.Logger.Fatalf("Failed to unmarshal configuration file: %s", err)
		return
	}
}
