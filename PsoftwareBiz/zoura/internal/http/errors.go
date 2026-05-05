// Copyright © 2024 The Author (dropout/dropout1337)
// Licensed under the terms in the LICENSE file found in the root directory.
// For licensing inquiries: floralleafs@gmail.com

package http

import "fmt"

var (
	HttpBadRequest             = fmt.Errorf("http/bad request")
	HttpUnauthorized           = fmt.Errorf("http/unauthorized")
	HttpInternalServerError    = fmt.Errorf("http/internal server error")
	HttpBlacklistedHost        = fmt.Errorf("http/blacklisted host")
	HttpAuthenticationRequired = fmt.Errorf("http/authentication required")
)
