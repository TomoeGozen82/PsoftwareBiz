// Copyright © 2024 The Author (dropout/dropout1337)
// Licensed under the terms in the LICENSE file found in the root directory.
// For licensing inquiries: floralleafs@gmail.com

package socks5

import "fmt"

var (
	Socks5InvalidVersion              = fmt.Errorf("socks5/invalid protocol version")
	Socks5InvalidCommand              = fmt.Errorf("socks5/invalid command")
	Socks5UnsupportedCommandVersion   = fmt.Errorf("socks5/unsupported command version")
	Socks5CommandNotSupported         = fmt.Errorf("socks5/command not supported")
	Socks5InvalidAuthenticationMethod = fmt.Errorf("socks5/invalid authentication method")
	Socks5InternalServerError         = fmt.Errorf("socks5/internal server error")
	Socks5InvalidAuthenticationHeader = fmt.Errorf("socks5/invalid authentication header")
	Socks5FailedToReadAuthentication  = fmt.Errorf("socks5/failed to read authentication")
	Socks5InvalidAuthentication       = fmt.Errorf("socks5/invalid authentication")
	Socks5FailedToEstablishConnection = fmt.Errorf("socks5/failed to establish connection")
	Socks5BlacklistedHost             = fmt.Errorf("socks5/blacklisted host")
	Socks5FailedCopy                  = fmt.Errorf("socks5/failed to copy connections")
	Socks5UnsupportedAddressType      = fmt.Errorf("socks5/unsupported address type")
)
