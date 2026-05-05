// Copyright © 2024 The Author (dropout/dropout1337)
// Licensed under the terms in the LICENSE file found in the root directory.
// For licensing inquiries: floralleafs@gmail.com

package cloudflare

import (
	"fmt"
	"net"
	"sync"
	"time"
)

var DefaultResolver = NewResolver()

type Resolver struct {
	cache     map[string]resolverEntry
	cacheLock sync.RWMutex
}

type resolverEntry struct {
	address    string
	expiration time.Time
}

func NewResolver() *Resolver {
	return &Resolver{
		cache: make(map[string]resolverEntry),
	}
}

func (r *Resolver) Resolve(domain string) (string, error) {
	r.cacheLock.RLock()
	entry, found := r.cache[domain]
	r.cacheLock.RUnlock()

	if found && entry.expiration.After(time.Now()) {
		return entry.address, nil
	}

	ips, err := net.LookupIP(domain)
	if err != nil {
		return "", err
	}

	address := r.selectAddress(ips)

	r.cacheLock.Lock()
	r.cache[domain] = resolverEntry{
		address:    address,
		expiration: time.Now().Add(5 * time.Minute),
	}
	r.cacheLock.Unlock()

	return address, nil
}

func (r *Resolver) selectAddress(ips []net.IP) string {
	for _, ip := range ips {
		if mappedAddress := r.resolveWithMappings(ip); mappedAddress != "" {
			return mappedAddress
		}
	}

	for _, ip := range ips {
		if ip.To4() == nil {
			return formatIPAddress(ip)
		}
	}

	return formatIPAddress(ips[0])
}

func (r *Resolver) resolveWithMappings(ip net.IP) string {
	for _, mapping := range mapEntries {
		if mapping.IPRange.Contains(ip) {
			return formatIPAddress(mapping.Host)
		}
	}
	return ""
}

func formatIPAddress(ip net.IP) string {
	if ip.To4() == nil {
		return fmt.Sprintf("[%s]", ip.String())
	}
	return ip.String()
}
