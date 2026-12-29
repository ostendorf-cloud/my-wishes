// SPDX-License-Identifier: Apache-2.0

package accountmail

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net"
	"net/http/httptest"
	"net/mail"
	"net/textproto"
	"strings"
	"testing"
	"time"

	"github.com/ostendorf-cloud/accounts-go"

	"github.com/ostendorf-cloud/my-wishes/internal/config"
)

func TestDelivery(t *testing.T) {
	t.Parallel()
	cert := httptest.NewTLSServer(nil)
	defer cert.Close()
	roots := x509.NewCertPool()
	roots.AddCert(cert.Certificate())
	for _, tc := range []struct {
		name, mode       string
		noTLS, untrusted bool
	}{
		{name: "tls", mode: "tls"},
		{name: "starttls", mode: "starttls"},
		{name: "no STARTTLS", mode: "starttls", noTLS: true},
		{name: "untrusted certificate", mode: "starttls", untrusted: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mode := tc.mode
			listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = listener.Close() }()
			result := make(chan string, 1)
			go func() {
				transcript := ""
				defer func() { result <- transcript }()
				conn, err := listener.Accept()
				if err != nil {
					return
				}
				defer func() { _ = conn.Close() }()
				_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
				if mode == "tls" {
					conn = tls.Server(conn, cert.TLS)
				}
				c := textproto.NewConn(conn)
				_ = c.PrintfLine("220 localhost")
				for {
					line, err := c.ReadLine()
					if err != nil {
						return
					}
					transcript += line + "\n"
					switch strings.Fields(line)[0] {
					case "EHLO":
						if tc.noTLS {
							_ = c.PrintfLine("250 localhost")
							continue
						}
						_ = c.PrintfLine("250-localhost\r\n250 STARTTLS")
					case "STARTTLS":
						if tc.noTLS {
							_ = c.PrintfLine("502 unsupported")
							continue
						}
						_ = c.PrintfLine("220 go")
						c = textproto.NewConn(tls.Server(conn, cert.TLS))
					case "DATA":
						_ = c.PrintfLine("354 send")
						data, err := c.ReadDotBytes()
						if err != nil {
							return
						}
						transcript += string(data)
						_ = c.PrintfLine("250 ok")
					case "QUIT":
						_ = c.PrintfLine("221 bye")
						return
					default:
						_ = c.PrintfLine("250 ok")
					}
				}
			}()
			sender := Sender{roots: roots, Origin: "https://app.example.org", SMTP: config.SMTP{Host: "127.0.0.1", Port: listener.Addr().(*net.TCPAddr).Port, TLS: mode, From: mail.Address{Name: "My Wishes", Address: "sender@example.org"}}}
			if tc.untrusted {
				sender.roots = x509.NewCertPool()
			}
			err = sender.Send(t.Context(), accounts.Message{Purpose: accounts.DeletionConfirmation, Recipient: "reader@example.org", Token: "sample", ExpiresAt: time.Now()})
			transcript := <-result
			if tc.noTLS || tc.untrusted {
				if !errors.Is(err, errDelivery) || !strings.Contains(transcript, "EHLO") || strings.Contains(transcript, "MAIL FROM") || (tc.untrusted && !strings.Contains(transcript, "STARTTLS")) {
					t.Error("expected TLS failure before the envelope")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{"MAIL FROM:<sender@example.org>", "From: \"My Wishes\" <sender@example.org>", "RCPT TO:<reader@example.org>", "https://app.example.org/de-DE/account-deletion#sample", "Expires"} {
				if !strings.Contains(transcript, want) {
					t.Error("missing envelope or message field", want)
				}
			}
		})
	}
}

func TestSuppressionAndFailure(t *testing.T) {
	t.Parallel()
	s := Sender{}
	if err := s.Send(t.Context(), accounts.Message{Purpose: accounts.NewSignIn}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := s.Send(ctx, accounts.Message{Purpose: accounts.Confirmation, Recipient: "reader@example.org"}); !errors.Is(err, errDelivery) {
		t.Fatal("expected redacted delivery failure")
	}
	var w Workers
	gate := make(chan struct{})
	for range 8 {
		if !w.Submit(func(context.Context) { <-gate }) {
			t.Error("rejected work")
		}
	}
	if w.Submit(func(context.Context) {}) {
		t.Error("unbounded work")
	}
	close(gate)
	w.Close(time.Now().Add(time.Minute))
	if w.Submit(func(context.Context) {}) {
		t.Error("accepted after shutdown")
	}
}

func TestShutdownDeadline(t *testing.T) {
	t.Parallel()
	var w Workers
	finished := make(chan error, 1)
	if !w.Submit(func(ctx context.Context) {
		select {
		case <-ctx.Done():
			finished <- ctx.Err()
		case <-time.After(2 * time.Second):
			finished <- errors.New("shutdown did not cancel mail")
		}
	}) {
		t.Fatal("rejected work")
	}
	w.Close(time.Now())
	if err := <-finished; !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
