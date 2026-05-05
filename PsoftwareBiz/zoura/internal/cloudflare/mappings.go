// Copyright © 2024 The Author (dropout/dropout1337)
// Licensed under the terms in the LICENSE file found in the root directory.
// For licensing inquiries: floralleafs@gmail.com

package cloudflare

import "net"

type mapEntry struct {
	IPRange net.IPNet
	Host    net.IP
}

var mapEntries = []mapEntry{
	{IPRange: mustParseCIDR("103.21.244.0/22"), Host: net.ParseIP("2606:4700::")},
	{IPRange: mustParseCIDR("103.22.200.0/22"), Host: net.ParseIP("2606:4700::")},
	{IPRange: mustParseCIDR("103.31.4.0/22"), Host: net.ParseIP("2606:4700::")},
	{IPRange: mustParseCIDR("104.16.0.0/13"), Host: net.ParseIP("2606:4700::")},
	{IPRange: mustParseCIDR("104.24.0.0/14"), Host: net.ParseIP("2606:4700::")},
	{IPRange: mustParseCIDR("108.162.192.0/18"), Host: net.ParseIP("2606:4700::")},
	{IPRange: mustParseCIDR("131.0.72.0/22"), Host: net.ParseIP("2606:4700::")},
	{IPRange: mustParseCIDR("141.101.64.0/18"), Host: net.ParseIP("2606:4700::")},
	{IPRange: mustParseCIDR("162.158.0.0/15"), Host: net.ParseIP("2606:4700::")},
	{IPRange: mustParseCIDR("172.64.0.0/13"), Host: net.ParseIP("2606:4700::")},
	{IPRange: mustParseCIDR("173.245.48.0/20"), Host: net.ParseIP("2606:4700::")},
	{IPRange: mustParseCIDR("188.114.96.0/20"), Host: net.ParseIP("2606:4700::")},
	{IPRange: mustParseCIDR("190.93.240.0/20"), Host: net.ParseIP("2606:4700::")},
	{IPRange: mustParseCIDR("197.234.240.0/22"), Host: net.ParseIP("2606:4700::")},
	{IPRange: mustParseCIDR("198.41.128.0/17"), Host: net.ParseIP("2606:4700::")},
}

func mustParseCIDR(s string) net.IPNet {
	_, ipNet, err := net.ParseCIDR(s)
	if err != nil {
		panic(err)
	}
	return *ipNet
}
