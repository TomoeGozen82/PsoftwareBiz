package upstreams

import (
	"bufio"
	"os"
	"zorua/internal/configuration"
	"zorua/pkg/logging"
)

var Proxies []string

func init() {
	if !configuration.Cfg.Upstreams.Enabled {
		return
	}

	file, err := os.Open(configuration.Cfg.Upstreams.File)
	if err != nil {
		logging.Logger.Fatal("Failed to open upstreams file: ", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		Proxies = append(Proxies, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return
	}
}
