// SPDX-License-Identifier: Apache-2.0

package app_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ostendorf-cloud/accounts-go"

	"github.com/ostendorf-cloud/my-wishes/internal/app"
	"github.com/ostendorf-cloud/my-wishes/internal/auth"
	"github.com/ostendorf-cloud/my-wishes/internal/db"
	"github.com/ostendorf-cloud/my-wishes/internal/httpserver"
)

func TestSharedBrowserAccounts(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	e := newEnv(t)
	logger := slog.New(slog.DiscardHandler)
	opts := auth.Options{DB: e.pool, Logger: logger, Limiter: auth.NewLimiter(20, time.Minute, e.clock.Now), Now: e.clock.Now, Cookies: auth.Cookies{Insecure: true, SessionTTL: time.Hour}, TOTPKey: make([]byte, 32), SignupEnabled: true}
	deletion := accounts.DeletionConfig{Cleanup: e.app.Owner.CleanupAccount}
	if _, err := auth.NewBrowserAccounts(ctx, opts, origin, deletion); err == nil {
		t.Fatal("served before import")
	}
	if err := db.Cutover(ctx, e.dbURL, logger, nil); err != nil {
		t.Fatal(err)
	}
	browser, err := auth.NewBrowserAccounts(ctx, opts, origin, deletion)
	if err != nil {
		t.Fatal(err)
	}
	h, err := httpserver.New(httpserver.Options{Logger: logger, Metrics: httpserver.NewMetrics(), AllowedOrigins: []string{origin}, AllowedHosts: []string{"127.0.0.1"}, Accounts: browser, Sessions: browser, API: app.Handlers{}})
	if err != nil {
		t.Fatal(err)
	}
	e.server = httptest.NewServer(h)
	t.Cleanup(e.server.Close)
	c := e.client()
	credentials := map[string]string{"email": "ada@example.com", "password": password}
	c.origin = "https://elsewhere.example"
	if res := c.post("/v1/accounts", credentials); res.Status != http.StatusForbidden {
		t.Fatalf("foreign signup: %d", res.Status)
	}
	c.origin = origin
	if res := c.post("/v1/accounts", credentials); res.Status != http.StatusCreated {
		t.Fatalf("signup: %d", res.Status)
	}
	if e.count("SELECT count(*) FROM owners WHERE password_hash IS NULL") != 1 {
		t.Fatal("missing owner projection")
	}
	const current = "/v1/sessions/current"
	if res := c.get(current); res.Status != http.StatusOK {
		t.Fatalf("current: %d", res.Status)
	}
	c.noCSRF = true
	if res := c.delete(current); res.Status != http.StatusForbidden {
		t.Fatalf("missing CSRF: %d", res.Status)
	}
	c.noCSRF = false
	if res := c.delete(current); res.Status != http.StatusNoContent || len(c.cookies) != 0 {
		t.Fatalf("logout: %d", res.Status)
	}
	if res := c.post("/v1/sessions", credentials); res.Status != http.StatusOK {
		t.Fatalf("login: %d", res.Status)
	}
	if res := c.post("/v1/accounts/current/deletion", map[string]string{"current_password": password}); res.Status != http.StatusAccepted || len(c.cookies) != 0 {
		t.Fatalf("deletion: %d", res.Status)
	}
	if err := browser.Accounts.RunPendingDeletions(ctx); err != nil {
		t.Fatal(err)
	}
	if e.count("SELECT count(*) FROM owners") != 0 {
		t.Fatal("owner remains")
	}
}
