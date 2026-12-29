// SPDX-License-Identifier: Apache-2.0

package config

import (
	"errors"
	"net"
	"net/mail"
	"strings"
)

// SMTP configures delivery of mailbox and account deletion messages.
type SMTP struct {
	Host, TLS      string
	Port           int
	User, Password Secret
	From           mail.Address
}

func (r *reader) smtp() SMTP {
	s := SMTP{Host: r.value("SMTP_HOST", ""), Port: r.integer("SMTP_PORT", 587, 1, 65535), TLS: r.value("SMTP_TLS", "starttls"), User: Secret(r.value("SMTP_USER", "")), Password: Secret(r.secret("SMTP_PASSWORD"))}
	if s.Host == "" {
		return SMTP{}
	}
	if net.ParseIP(s.Host) == nil && (strings.ContainsAny(s.Host, " /:@?#\\\r\n\t") || strings.Trim(s.Host, ".") == "") {
		r.fail("SMTP_HOST", errors.New("expected a hostname or IP address"))
	}
	if s.TLS != "starttls" && s.TLS != "tls" {
		r.fail("SMTP_TLS", errors.New("use starttls or tls"))
	}
	if (s.User == "") != (s.Password == "") {
		r.fail("SMTP_USER", errors.New("set user and password together"))
	}
	raw, _ := r.lookup(Prefix + "SMTP_FROM")
	from, err := mail.ParseAddress(raw)
	if err != nil || strings.ContainsAny(raw+from.Name+from.Address, "\r\n") || strings.ContainsAny(from.Address, "<> ") {
		r.fail("SMTP_FROM", errors.New("expected one sender mailbox"))
		return SMTP{}
	}
	if from.Name == "" {
		from.Name = "My Wishes"
	}
	s.From = *from
	return s
}
