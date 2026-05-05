package resolver

import (
	"context"
	"net"
	"sync"
	"time"
)

var DefaultResolver = New(15*time.Minute, "1.1.1.1:53") // Default to Google DNS

type cacheEntry struct {
	ips     []net.IP
	expires time.Time
}

type Resolver struct {
	cache     sync.Map
	resolver  *net.Resolver
	cacheTTL  time.Duration
	dnsServer string
}

func New(cacheTTL time.Duration, dnsServer string) *Resolver {
	dialer := &net.Dialer{
		Timeout: 5 * time.Second,
	}

	customResolver := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			return dialer.DialContext(ctx, "udp", dnsServer)
		},
	}

	return &Resolver{
		cache:     sync.Map{},
		resolver:  customResolver,
		cacheTTL:  cacheTTL,
		dnsServer: dnsServer,
	}
}

func (r *Resolver) GetDNSServer() string {
	return r.dnsServer
}

func (r *Resolver) SetDNSServer(dnsServer string) {
	r.dnsServer = dnsServer
	dialer := &net.Dialer{
		Timeout: 5 * time.Second,
	}

	r.resolver = &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			return dialer.DialContext(ctx, "udp", dnsServer)
		},
	}
}

func (r *Resolver) LookupIP(host string) ([]net.IP, error) {
	now := time.Now()

	if entry, found := r.cache.Load(host); found {
		cachedEntry := entry.(cacheEntry)
		if cachedEntry.expires.After(now) {
			return cachedEntry.ips, nil
		}
		r.cache.Delete(host)
	}

	ips, err := r.resolver.LookupIP(context.Background(), "ip", host)
	if err == nil && len(ips) > 0 {
		r.cache.Store(host, cacheEntry{
			ips:     ips,
			expires: now.Add(r.cacheTTL),
		})
	}

	return ips, err
}
