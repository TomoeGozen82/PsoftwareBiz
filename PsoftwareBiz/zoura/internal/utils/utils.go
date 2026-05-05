// Copyright © 2024 The Author (dropout/dropout1337)
// Licensed under the terms in the LICENSE file found in the root directory.
// For licensing inquiries: floralleafs@gmail.com

package utils

import (
	"fmt"
	"hash/fnv"
	"math/big"
	"net"
	"regexp"
	"strings"
)

func CalculateIPSize(ipStr string) *big.Int {
	ip, ipNet, err := net.ParseCIDR(ipStr)
	if err != nil {
		ip = net.ParseIP(ipStr)
		if ip == nil {
			return big.NewInt(0)
		}

		if strings.Contains(ipStr, ":") {
			return big.NewInt(1)
		} else {
			return big.NewInt(1)
		}
	}

	ones, bits := ipNet.Mask.Size()
	return new(big.Int).Lsh(big.NewInt(1), uint(bits-ones))
}

func ParseUsername(password string) (string, map[string]string) {
	matches := make(map[string]string)

	for _, match := range regexp.MustCompile(`-([^-]+)-([^-@]+)`).FindAllStringSubmatch(password, -1) {
		password = strings.ReplaceAll(password, fmt.Sprintf("-%v-%v", match[1], match[2]), "")
		matches[match[1]] = match[2]
	}

	return password, matches
}

func StringToInt(input string, max int) int {
	hash := fnv.New64a()

	_, err := hash.Write([]byte(input))
	if err != nil {
		return 0
	}

	return int(hash.Sum64() % uint64(max))
}
