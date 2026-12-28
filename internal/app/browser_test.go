// SPDX-License-Identifier: Apache-2.0

package app_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/ostendorf-cloud/accounts-go"

	"github.com/ostendorf-cloud/my-wishes/internal/app"
	"github.com/ostendorf-cloud/my-wishes/internal/auth"
	"github.com/ostendorf-cloud/my-wishes/internal/db"
	"github.com/ostendorf-cloud/my-wishes/internal/httpserver"
)

func sharedBrowser(t *testing.T, provider *auth.OIDCOptions) (*env, *auth.BrowserAccounts) {
	t.Helper()
	ctx := t.Context()
	e := newEnv(t)
	logger := slog.New(slog.DiscardHandler)
	opts := auth.Options{DB: e.pool, Logger: logger, Limiter: auth.NewLimiter(100, time.Minute, e.clock.Now), Now: e.clock.Now, Cookies: auth.Cookies{Insecure: true, SessionTTL: time.Hour}, TOTPKey: make([]byte, 32), SignupEnabled: provider == nil, OIDC: provider}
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
	return e, browser
}

func TestSharedBrowserAccounts(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	e, browser := sharedBrowser(t, nil)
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

func TestSharedProviderReturn(t *testing.T) {
	t.Parallel()
	p := newFakeProvider(t)
	e, _ := sharedBrowser(t, &auth.OIDCOptions{Issuer: p.server.URL, ClientID: oidcClientID, ClientSecret: "secret", AppOrigin: origin, RedirectURL: oidcRedirect, Name: "Test provider", RequiredClaim: "groups", RequiredValue: "members"})
	const email = "ada@example.com"
	const subject = "a31813a0-75c4-48f1-af7a-87eac50c08de"
	const results = "/v1/oidc/results"
	attempt := func(sub string, allowed, verified bool) response {
		t.Helper()
		c := e.client()
		start := c.post("/v1/sessions/oidc/start", map[string]any{"provider": "keycloak", "redirect": true})
		if start.Status != 200 {
			t.Fatalf("provider start: %d", start.Status)
		}
		var v struct {
			URL string `json:"authorization_url"`
			ID  string `json:"attempt_id"`
		}
		start.decode(t, &v)
		u, err := url.Parse(v.URL)
		if err != nil {
			t.Fatal("invalid provider URL")
		}
		q := u.Query()
		claims := map[string]any{"iss": p.server.URL, "sub": sub, "aud": oidcClientID, "nonce": q.Get("nonce"), "email": email, "email_verified": verified, "exp": time.Now().Add(time.Hour).Unix(), "iat": time.Now().Unix()}
		if allowed {
			claims["groups"] = []string{"members"}
		}
		p.mu.Lock()
		p.codes["example"] = pendingCode{claims: claims, challenge: q.Get("code_challenge")}
		p.mu.Unlock()
		callback := c.get("/auth/oidc/callback?code=example&state=" + url.QueryEscape(q.Get("state")))
		if callback.Status != 303 || callback.Header.Get("Location") != origin+"/account/return" || c.cookies["wishlist_session"] != nil {
			t.Fatalf("callback: %d", callback.Status)
		}
		body := map[string]string{"attempt_id": v.ID}
		if res := e.client().post(results, body); res.Status != 410 {
			t.Fatalf("wrong browser: %d", res.Status)
		}
		before := c.copy()
		res := c.post(results, body)
		if replay := before.post(results, body); replay.Status != 410 {
			t.Fatalf("replayed result: %d", replay.Status)
		}
		return res
	}
	for _, tc := range []struct {
		sub               string
		allowed, verified bool
		want              int
	}{
		{subject, true, false, 403}, {subject, true, true, 200}, {subject, false, true, 403}, {subject, true, false, 200}, {"other", true, true, 403},
	} {
		if res := attempt(tc.sub, tc.allowed, tc.verified); res.Status != tc.want {
			t.Fatalf("provider return %+v: %d", tc, res.Status)
		}
	}
	if e.count("SELECT count(*) FROM oidc_identities") != 1 || e.count("SELECT count(*) FROM owners") != 1 {
		t.Fatal("identity collision changed ownership")
	}
}
