// Copyright © 2024 The Author (dropout/dropout1337)
// Licensed under the terms in the LICENSE file found in the root directory.
// For licensing inquiries: floralleafs@gmail.com

package http

import (
	"net"
	"net/http"
	"sync"
	"time"
	"zorua/internal/database"
)

// Sagebot_Whitelist Discord: 765522766681473044
// Ticket-765
var Sagebot_Whitelist = []string{
	"11151", "12100", "12101", "12102", "12103", "12104", "12105", "12200", "12201", "12202", "12203", "12204", "12205", "12300", "12301", "12302", "12303", "12304", "12305", "12400", "12401", "12402", "12403", "12404", "12405", "12500", "12501", "12502", "12503", "12504", "12505", "12600", "12601", "12602", "12603", "12604", "12605",
}

type Connection struct {
	ip        string
	username  string
	user      *database.User
	arguments map[string]string
	req       *http.Request
}

type cachedSession struct {
	ip      *net.IP
	expires time.Time
}

var (
	sessions = sync.Map{}
)
