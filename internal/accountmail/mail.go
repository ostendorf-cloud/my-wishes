// SPDX-License-Identifier: Apache-2.0

// Package accountmail delivers account proofs and deletion receipts.
package accountmail

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"mime"
	"net"
	"net/mail"
	"net/smtp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ostendorf-cloud/accounts-go"

	"github.com/ostendorf-cloud/my-wishes/internal/config"
)

// Sender uses only the configured origin, even for requests behind a proxy.
type Sender struct {
	roots  *x509.CertPool
	SMTP   config.SMTP
	Origin string
}

var errDelivery = errors.New("account mail delivery failed")

// Send suppresses sign-in notices. Password recovery stays with the operator.
func (s Sender) Send(ctx context.Context, m accounts.Message) error {
	var subject, body, path string
	switch m.Purpose {
	case accounts.InvitationMail, accounts.InvitationConfirmation, accounts.PasswordReset, accounts.EmailSignIn, accounts.NewSignIn:
		return nil
	case accounts.Confirmation:
		subject = "Confirm email / E-Mail-Adresse bestätigen"
		path = "/confirm-email"
		body = "Confirm your email address. This does not delete your account.\r\nBestätige deine E-Mail-Adresse. Dein Konto bleibt bestehen."
	case accounts.DeletionConfirmation:
		subject = "Confirm account deletion / Kontolöschung bestätigen"
		path = "/account-deletion"
		body = "Open this link to review and confirm deletion. Ignore it to keep your account.\r\nÖffne den Link, um die Löschung zu bestätigen. Ignoriere ihn, wenn du dein Konto behalten willst."
	case accounts.DeletionCompleted:
		subject = "Account deleted / Konto gelöscht"
		body = "We deleted your My Wishes account.\r\nWir haben dein Konto bei My Wishes gelöscht."
	default:
		return nil
	}
	if path != "" {
		body += "\r\n\r\nEnglish: " + s.Origin + "/en-US" + path + "#" + m.Token + "\r\nDeutsch: " + s.Origin + "/de-DE" + path + "#" + m.Token + "\r\nExpires / Gültig bis " + m.ExpiresAt.UTC().Format(time.RFC1123)
	}
	to, err := mail.ParseAddress(m.Recipient)
	if err != nil || to.Address != m.Recipient || strings.ContainsAny(m.Recipient, "<>\r\n") {
		return errDelivery
	}
	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nDate: %s\r\nSubject: My Wishes - %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\nContent-Transfer-Encoding: 8bit\r\n\r\n%s\r\n", s.SMTP.From.String(), to.String(), time.Now().UTC().Format(time.RFC1123Z), mime.QEncoding.Encode("utf-8", subject), body)
	if err := s.deliver(ctx, to.Address, msg, &tls.Config{RootCAs: s.roots, ServerName: s.SMTP.Host, MinVersion: tls.VersionTLS12}); err != nil {
		return errDelivery
	}
	return nil
}

func (s Sender) deliver(ctx context.Context, to, msg string, secure *tls.Config) error {
	cfg := s.SMTP
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	raw, err := (&net.Dialer{}).DialContext(ctx, "tcp", net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)))
	if err != nil {
		return err
	}
	// Interrupt established connections too when the shutdown budget expires.
	stop := context.AfterFunc(ctx, func() { _ = raw.Close() })
	defer stop()
	defer func() { _ = raw.Close() }()
	deadline, _ := ctx.Deadline()
	if err = raw.SetDeadline(deadline); err != nil {
		return err
	}
	conn := raw
	if cfg.TLS == "tls" {
		conn = tls.Client(raw, secure)
	}
	c, err := smtp.NewClient(conn, cfg.Host)
	if err != nil {
		return err
	}
	defer func() { _ = c.Close() }()
	if cfg.TLS != "tls" {
		if err = c.StartTLS(secure); err != nil {
			return err
		}
	}
	if cfg.User != "" {
		if err = c.Auth(smtp.PlainAuth("", cfg.User.Reveal(), cfg.Password.Reveal(), cfg.Host)); err != nil {
			return err
		}
	}
	if err = c.Mail(cfg.From.Address); err != nil {
		return err
	}
	if err = c.Rcpt(to); err != nil {
		return err
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err = w.Write([]byte(msg)); err != nil {
		return err
	}
	if err = w.Close(); err != nil {
		return err
	}
	_ = c.Quit()
	return nil
}

// Workers caps in-flight submissions without blocking HTTP handlers.
type Workers struct {
	mu     sync.Mutex
	closed bool
	slots  chan struct{}
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

// Submit starts work immediately or refuses it when all slots are busy.
func (w *Workers) Submit(job func(context.Context)) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return false
	}
	if w.slots == nil {
		w.ctx, w.cancel = context.WithCancel(context.Background())
		w.slots = make(chan struct{}, 8)
	}
	select {
	case w.slots <- struct{}{}:
		w.wg.Go(func() {
			defer func() { <-w.slots }()
			ctx, cancel := context.WithTimeout(w.ctx, 25*time.Second)
			defer cancel()
			job(ctx)
		})
		return true
	default:
		return false
	}
}

// Close stops admission and waits for accepted work.
func (w *Workers) Close(deadline time.Time) {
	w.mu.Lock()
	w.closed = true
	if w.cancel != nil {
		timer := time.AfterFunc(time.Until(deadline), w.cancel)
		defer timer.Stop()
		defer w.cancel()
	}
	w.mu.Unlock()
	w.wg.Wait()
}
