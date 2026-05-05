// Copyright © 2024 The Author (dropout/dropout1337)
// Licensed under the terms in the LICENSE file found in the root directory.
// For licensing inquiries: floralleafs@gmail.com

package algorithm

import (
	"fmt"
	"hash/fnv"
	"math/rand"
	"net"
)

type Algorithm struct {
	notations []*net.IPNet
}

type Seed struct {
	subnet *net.IPNet
	rnd    *rand.Rand
}

func New(subnets []string) (*Algorithm, error) {
	notations := make([]*net.IPNet, 0)

	for _, subnet := range subnets {
		_, ipNet, err := net.ParseCIDR(subnet)
		if err != nil {
			return nil, fmt.Errorf("NewAlgorithm: %w", err)
		}

		notations = append(notations, ipNet)
	}

	return &Algorithm{
		notations: notations,
	}, nil
}

func (a *Algorithm) parseSeed(seed string) (*Seed, error) {
	hash := fnv.New64a()

	_, err := hash.Write([]byte(seed))
	if err != nil {
		return nil, fmt.Errorf("parseSeed: %w", err)
	}

	return &Seed{
		subnet: a.notations[hash.Sum64()%uint64(len(a.notations))],
		rnd:    rand.New(rand.NewSource(int64(hash.Sum64()))),
	}, nil
}

func (a *Algorithm) IP(seed ...string) (*net.IP, error) {
	var (
		cidr *net.IPNet
		rnd  *rand.Rand
	)

	if len(seed) == 0 {
		cidr = a.notations[rand.Intn(len(a.notations))]
		rnd = rand.New(rand.NewSource(rand.Int63()))
	} else {
		s, err := a.parseSeed(seed[0])
		if err != nil {
			return nil, fmt.Errorf("IP: %w", err)
		}

		cidr = s.subnet
		rnd = s.rnd
	}

	ip := make(net.IP, len(cidr.IP))
	copy(ip, cidr.IP)

	for i := len(ip) - 1; i >= 0; i-- {
		if cidr.Mask[i] == 0xff {
			ip[i] = cidr.IP[i]
		} else if cidr.Mask[i] == 0 {
			ip[i] = byte(rnd.Intn(256))
		} else {
			subnetValue := cidr.IP[i] & cidr.Mask[i]

			var hostValue byte
			hostValue = byte(rnd.Intn(256) & int(^cidr.Mask[i]))

			ip[i] = subnetValue | hostValue
		}
	}

	return &ip, nil
}
