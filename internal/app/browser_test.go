// SPDX-License-Identifier: Apache-2.0

package app_test

import (
	"bytes"
	"context"
	"crypto/x509"
	"encoding/base32"
	"image/jpeg"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/ostendorf-cloud/accounts-go"

	"github.com/ostendorf-cloud/my-wishes/internal/api/gen"
	"github.com/ostendorf-cloud/my-wishes/internal/app"
	"github.com/ostendorf-cloud/my-wishes/internal/auth"
	"github.com/ostendorf-cloud/my-wishes/internal/config"
	"github.com/ostendorf-cloud/my-wishes/internal/db"
	"github.com/ostendorf-cloud/my-wishes/internal/httpserver"
	"github.com/ostendorf-cloud/my-wishes/internal/picture/picturetest"
	"github.com/ostendorf-cloud/my-wishes/internal/preview"
)

func sharedBrowser(t *testing.T) (*env, *auth.BrowserAccounts) {
	t.Helper()
	ctx := t.Context()
	e := preparedEnv(t)
	logger := slog.New(slog.DiscardHandler)
	opts := auth.Options{DB: e.pool, Logger: logger, Limiter: auth.NewLimiter(100, time.Minute, e.clock.Now), Now: e.clock.Now, Cookies: auth.Cookies{Insecure: true, SessionTTL: time.Hour}, TOTPKey: make([]byte, 32), SignupEnabled: true}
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
	e, browser := sharedBrowser(t)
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
	profilePicture(t, c)
	if res := c.post("/v1/accounts/current/deletion", map[string]string{"current_password": password}); res.Status != http.StatusAccepted || len(c.cookies) != 0 {
		t.Fatalf("deletion: %d", res.Status)
	}
	if err := browser.Accounts.RunPendingDeletions(ctx); err != nil {
		t.Fatal(err)
	}
	if e.count("SELECT count(*) FROM owners") != 0 || e.count("SELECT count(*) FROM account_profiles") != 0 {
		t.Fatal("owner remains")
	}
}

func TestSharedProviderReturn(t *testing.T) {
	t.Parallel()
	p := newFakeProvider(t)
	p.redirect = "https://api.wishes.test/auth/oidc/callback"
	e := newEnv(t, withOIDC(p), separateAPI, func(cfg *config.Config) {
		cfg.SignupEnabled = false
		cfg.OIDC.Kind = "keycloak"
		cfg.OIDC.RequiredClaim = "groups"
		cfg.OIDC.RequiredValue = "members"
	})
	const email = "ada@example.com"
	const subject = "a31813a0-75c4-48f1-af7a-87eac50c08de"
	const login, link, proof = providerLogin, providerLink, providerProof
	attempt := func(c *client, path, sub string, allowed, verified bool) response {
		t.Helper()
		return signIn{sub: sub, email: email, verified: verified}.shared(t, p, c, path, allowed)
	}
	for _, tc := range []struct {
		sub               string
		allowed, verified bool
		want              int
	}{
		{subject, true, false, 403}, {subject, true, true, 200}, {subject, false, true, 403}, {subject, true, false, 200}, {"other", true, true, 403},
	} {
		if res := attempt(e.client(), login, tc.sub, tc.allowed, tc.verified); res.Status != tc.want {
			t.Fatalf("provider return %+v: %d", tc, res.Status)
		}
	}
	if n := e.counter("my_wishes_accounts_created_total"); n != 1 {
		t.Fatalf("provider creations = %v, want 1", n)
	}
	if e.count("SELECT count(*) FROM oidc_identities") != 1 || e.count("SELECT count(*) FROM owners") != 1 {
		t.Fatal("identity collision changed ownership")
	}

	c := e.client()
	if res := attempt(c, login, subject, true, true); res.Status != 200 {
		t.Fatalf("returning owner: %d", res.Status)
	}
	const unlink = "/v1/accounts/current/oidc/unlink"
	target := map[string]any{"provider": "keycloak", "subject": subject}
	if res := c.post(unlink, target); res.Status != 409 {
		t.Fatalf("unlink last method: %d", res.Status)
	}
	c.noCSRF = true
	if res := c.post(link, map[string]any{"provider": "keycloak", "redirect": true}); res.Status != 403 {
		t.Fatalf("link without csrf: %d", res.Status)
	}
	c.noCSRF = false
	if res := attempt(c, link, "linked", true, true); res.Status != 204 {
		t.Fatalf("link: %d", res.Status)
	}
	for _, path := range []string{"/v1/sign-in-methods", "/v1/accounts/current/sign-in-methods"} {
		if res := c.get(path); res.Status != 200 || !bytes.Contains(res.Body, []byte(`"kind":"keycloak"`)) {
			t.Errorf("missing provider kind on %s", path)
		}
	}
	if res := c.post(unlink, target); res.Status != 204 {
		t.Fatalf("explicit unlink: %d", res.Status)
	}
	challenge := attempt(c, proof, "linked", true, true)
	if challenge.Status != 202 {
		t.Fatalf("fresh proof: %d", challenge.Status)
	}
	var v struct {
		Challenge string
		Operation string
	}
	challenge.decode(t, &v)
	if v.Challenge == "" || v.Operation != "change_password" {
		t.Fatal("missing proof or operation")
	}
	if res := c.post("/v1/accounts/current/deletion", map[string]string{"challenge": v.Challenge}); res.Status == 202 {
		t.Fatal("password challenge allowed deletion")
	}
	if res := c.post("/v1/accounts/current/password", map[string]string{"new_password": password, "challenge": v.Challenge}); res.Status != 403 {
		t.Fatalf("first password: %d", res.Status)
	}
}

func TestServerUsesOnlySharedCredentials(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	c.signup("ada@example.com")
	if n := e.counter("my_wishes_accounts_created_total"); n != 1 {
		t.Fatalf("password creations = %v, want 1", n)
	}
	if e.count("SELECT count(*) FROM accounts WHERE password_hash IS NOT NULL") != 1 || e.count("SELECT count(*) FROM owner_sessions") != 0 || e.count("SELECT count(*) FROM owners WHERE password_hash IS NOT NULL") != 0 {
		t.Fatal("server wrote legacy credentials")
	}
	for _, path := range []string{"/auth/login", "/auth/signup", "/auth/logout", "/me/password", "/me/delete", "/me/totp/setup", "/tokens"} {
		if res := c.post(path, map[string]any{}); res.Status != http.StatusNotFound {
			t.Errorf("%s still active: %d", path, res.Status)
		}
	}
	if res := c.get("/me"); res.Status != 200 {
		t.Fatalf("owner access: %d", res.Status)
	}
}

func TestLiveUpgradePreservesBrowserAndGuest(t *testing.T) {
	t.Parallel()
	e := preparedEnv(t)
	user, guest := e.client(), e.client()
	owner := user.signup(totpEmail)
	list := user.createList("Before migration")
	wish := user.createWish(list, map[string]any{"title": "Book"})
	f := sharedFixture{env: e, owner: user, list: list, token: user.share(list)}
	if res := guest.put(f.path(wish), map[string]any{}); res.Status >= 300 {
		t.Fatalf("reservation: %d", res.Status)
	}
	key := user.createToken("Reader", "read")
	factor := user.enableTotp()
	upgradeBrowser(t, e)
	if res := user.get(profilePath); res.Status != 200 {
		t.Fatalf("imported profile: %d", res.Status)
	}
	if res := user.get("/me"); res.Status != 200 {
		t.Fatalf("imported session: %d", res.Status)
	}
	if got := user.createList("After migration"); got.Id == list.Id {
		t.Fatal("missing second list")
	}
	if find(t, f.view(t, guest), wish).Mine == nil {
		t.Fatal("guest lost the reservation")
	}
	if res := e.rpc(key.Token, "tools/list", nil); res.Status != 200 {
		t.Fatalf("imported MCP key: %d", res.Status)
	}
	if res := user.post("/v1/accounts/current/api-keys", map[string]string{"name": "new", "scope": "read"}); res.Status == 201 {
		t.Fatal("import gave the session fresh proof")
	}
	if res := user.delete("/v1/sessions/current"); res.Status != 204 {
		t.Fatalf("logout: %d", res.Status)
	}
	if res := user.get("/me"); res.Status != 401 {
		t.Fatal("logout kept the session")
	}
	login := func(field, value string) int {
		t.Helper()
		client := e.client()
		res := client.post("/v1/sessions", loginBody())
		if res.Status != 202 {
			t.Fatalf("challenge: %d", res.Status)
		}
		var v struct{ Challenge string }
		res.decode(t, &v)
		res = client.post("/v1/sessions/complete", map[string]string{"challenge": v.Challenge, field: value})
		if res.Status == 200 {
			var account struct{ ID string }
			res.decode(t, &account)
			if account.ID != owner.Id.String() {
				t.Fatal("changed owner")
			}
		}
		return res.Status
	}
	for _, proof := range []struct{ field, value string }{{"totp_code", factor.code(e)}, {"recovery_code", factor.codes[0]}} {
		if status := login(proof.field, proof.value); status != 200 {
			t.Fatalf("imported %s: %d", proof.field, status)
		}
		if status := login(proof.field, proof.value); status != 401 {
			t.Fatalf("replayed %s: %d", proof.field, status)
		}
	}
	if find(t, f.view(t, guest), wish).Mine == nil {
		t.Fatal("owner logout changed guest access")
	}
}

func upgradeBrowser(t *testing.T, e *env) {
	t.Helper()
	e.server.Close()
	ctx := t.Context()
	box, err := auth.NewSecretBox(e.inputs.Config.TOTPKeyValue())
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Cutover(ctx, e.dbURL, e.inputs.Logger, box); err != nil {
		t.Fatal(err)
	}
	e.inputs.Metrics = httpserver.NewMetrics()
	e.app, err = app.New(ctx, e.inputs)
	if err != nil {
		t.Fatal(err)
	}
	e.prepared = false
	e.server = httptest.NewServer(e.app.Handler)
	t.Cleanup(e.server.Close)
}

func TestCleanupExpiresImportedSessions(t *testing.T) {
	t.Parallel()
	e := preparedEnv(t)
	e.client().signup("old@example.com")
	upgradeBrowser(t, e)
	e.clock.Advance(time.Hour)
	current := e.client()
	current.signup("current@example.com")
	if e.count("SELECT count(*) FROM sessions") != 2 || e.count("SELECT count(*) FROM owner_sessions") != 1 {
		t.Fatal("missing imported session")
	}
	waitForCleanup(t, e, 1)
	if res := current.get("/me"); res.Status != 200 {
		t.Fatal("cleanup removed a current session")
	}
}

func waitForCleanup(t *testing.T, e *env, remaining int) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		e.app.Auth.RunCleanup(ctx, 10*time.Millisecond)
	}()
	defer func() { cancel(); <-done }()
	deadline := time.Now().Add(5 * time.Second)
	for e.count("SELECT (SELECT count(*) FROM sessions) + (SELECT count(*) FROM owner_sessions)") != remaining {
		if time.Now().After(deadline) {
			t.Fatal("expired sessions remain")
		}
		<-time.After(10 * time.Millisecond)
	}
}

func TestCleanupExpiresAbandonedSetup(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	c.signup(totpEmail)
	factor := beginSharedSetup(t, c)
	wrong := map[string]string{"totp_code": factor.wrongCode(e)}
	if res := c.post(enroll+"/confirm", wrong); res.Status != 401 {
		t.Fatalf("wrong setup code = %d, want 401", res.Status)
	}
	e.clock.Advance(time.Hour)
	waitForCleanup(t, e, 0)
	if e.count("SELECT count(*) FROM credential_authorizations") != 0 {
		t.Fatal("abandoned setup authorization remains")
	}
}

func TestCleanupPreservesSetupLock(t *testing.T) {
	t.Parallel()
	p := newFakeProvider(t)
	e := newEnv(t, withOIDC(p))
	c := e.client()
	c.signup(totpEmail)
	if res := e.client().post("/v1/sessions", loginBody()); res.Status != 200 {
		t.Fatalf("password sign-in = %d", res.Status)
	}
	in := signIn{sub: "provider", email: "provider@example.com", verified: true}
	if res := in.shared(t, p, e.client(), providerLogin, true); res.Status != 200 {
		t.Fatalf("provider sign-in = %d", res.Status)
	}
	e.clock.Advance(49 * time.Minute)
	factor := beginSharedSetup(t, c)
	wrong := map[string]string{"totp_code": factor.wrongCode(e)}
	for _, want := range []int{401, 401, 401, 401, 429} {
		if res := c.post(enroll+"/confirm", wrong); res.Status != want {
			t.Fatalf("wrong setup code = %d, want %d", res.Status, want)
		}
	}
	e.clock.Advance(11 * time.Minute)
	waitForCleanup(t, e, 1)
	if e.count("SELECT count(*) FROM credential_authorizations WHERE stage='throttle' AND locked_until IS NOT NULL AND secret_ciphertext IS NULL") != 1 {
		t.Fatal("missing setup throttle")
	}
	next := e.client()
	if res := next.post("/v1/sessions", loginBody()); res.Status != 200 {
		t.Fatalf("new sign-in = %d", res.Status)
	}
	if res := next.post(enroll, map[string]string{"current_password": password}); res.Status != 429 {
		t.Fatalf("locked setup = %d", res.Status)
	}
	e.clock.Advance(4 * time.Minute)
	waitForCleanup(t, e, 1)
	if res := next.get("/me"); res.Status != 200 {
		t.Fatal("current session lost")
	}
}

func (e *env) tokensCreated() uint64 {
	e.t.Helper()
	rec := httptest.NewRecorder()
	e.metrics.Handler().ServeHTTP(rec, httptest.NewRequestWithContext(e.t.Context(), http.MethodGet, "/metrics", nil))
	if rec.Code != http.StatusOK {
		e.t.Fatalf("metrics status = %d", rec.Code)
	}
	const name = "my_wishes_api_tokens_created_total"
	var count uint64
	found := false
	for line := range strings.SplitSeq(rec.Body.String(), "\n") {
		if strings.HasPrefix(line, name+"{") {
			e.t.Fatal("unexpected labels on token creation counter")
		}
		value, ok := strings.CutPrefix(line, name+" ")
		if !ok {
			continue
		}
		n, err := strconv.ParseUint(value, 10, 64)
		if err != nil || found {
			e.t.Fatal("invalid or duplicate token creation counter")
		}
		count, found = n, true
	}
	if !found {
		e.t.Fatal("missing token creation counter")
	}
	return count
}

func TestSharedAccountRouteMetrics(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	c.signup("ada@example.com")
	want := e.tokensCreated() + 1
	key := c.createToken("Reader", "read")
	if got := e.tokensCreated(); got != want {
		t.Fatalf("after creation: got %d tokens created, want %d", got, want)
	}
	res := c.post("/v1/accounts/current/api-keys", map[string]string{"name": "Reader", "scope": "unsupported"})
	wantKeyRefusal(t, res, http.StatusForbidden, gen.Forbidden)
	if got := e.tokensCreated(); got != want {
		t.Fatalf("after scope refusal: got %d tokens created, want %d", got, want)
	}
	if res := c.delete("/v1/accounts/current/api-keys/" + key.Id.String()); res.Status != http.StatusNoContent {
		t.Fatalf("revoke key: %d", res.Status)
	}
	if got := e.tokensCreated(); got != want {
		t.Fatalf("after revocation: got %d tokens created, want %d", got, want)
	}
	c.get("/v1/sessions/current")
	c.post("/v1/accounts/current/deletion", map[string]string{"current_password": password})
	rec := httptest.NewRecorder()
	e.metrics.Handler().ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/metrics", nil))
	for _, route := range []string{"POST /api/v1/accounts", "DELETE /api/v1/accounts/current/api-keys/{id}", "GET /api/v1/sessions/current", "POST /api/v1/accounts/current/deletion"} {
		if !contains(rec.Body.Bytes(), `route="`+route+`"`) {
			t.Errorf("missing route %q", route)
		}
	}
	if contains(rec.Body.Bytes(), key.Id.String(), "unmatched") {
		t.Error("unexpected raw or unmatched route")
	}
}

const (
	providerResults = "/v1/oidc/results"
	providerLogin   = "/v1/sessions/oidc/start"
	providerLink    = "/v1/accounts/current/oidc/start"
	providerProof   = "/v1/accounts/current/credential-changes/oidc/start"
)

func (in signIn) shared(t *testing.T, p *fakeProvider, c *client, path string, allowed bool) response {
	e := c.env
	t.Helper()
	input := map[string]any{"provider": "keycloak", "redirect": true}
	if path == providerProof {
		input["operation"] = "change_password"
	}
	start := c.post(path, input)
	if cookie := c.cookies["wishlist_oidc"]; cookie == nil || cookie.MaxAge != 300 || cookie.Expires.IsZero() || !cookie.HttpOnly {
		t.Fatal("missing five-minute browser proof")
	}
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
	claims := map[string]any{"iss": p.server.URL, "sub": in.sub, "aud": oidcClientID, "nonce": q.Get("nonce"), "email": in.email, "email_verified": in.verified, "exp": time.Now().Add(time.Hour).Unix(), "iat": time.Now().Unix()}
	if path != providerLogin {
		if q.Get("prompt") != "login" || q.Get("max_age") != "0" {
			t.Fatal("missing fresh authentication request")
		}
		claims["auth_time"] = e.clock.Now().Unix()
	}
	if allowed {
		claims["groups"] = []string{"members"}
	}
	if in.claims != nil {
		in.claims(claims)
	}
	p.mu.Lock()
	p.codes["example"] = pendingCode{claims: claims, challenge: q.Get("code_challenge")}
	p.mu.Unlock()
	params := url.Values{"code": {"example"}, "state": {q.Get("state")}}
	if in.query != nil {
		in.query(params)
	}
	callback := c.get("/auth/oidc/callback?" + params.Encode())
	if callback.Status != 303 || callback.Header.Get("Location") != origin+"/account/return" || path == providerLogin && c.cookies["wishlist_session"] != nil {
		t.Fatalf("callback: %d", callback.Status)
	}
	if raw, ok := claims["picture"].(string); ok && raw != "" && contains(callback.Body, raw) {
		t.Fatal("picture disclosed on callback")
	}
	body := map[string]string{"attempt_id": v.ID}
	if res := e.client().post(providerResults, body); res.Status != 410 {
		t.Fatalf("wrong browser: %d", res.Status)
	}
	if in.before != nil {
		in.before(c)
	}
	before := c.copy()
	res := c.post(providerResults, body)
	if replay := before.post(providerResults, body); replay.Status != 410 {
		t.Fatalf("replayed result: %d", replay.Status)
	}
	return res
}

func TestSharedProviderFailureLogs(t *testing.T) {
	t.Parallel()
	p := newFakeProvider(t)
	e := preparedEnv(t, withOIDC(p))
	var logs bytes.Buffer
	e.inputs.Logger = slog.New(slog.NewJSONHandler(&logs, nil))
	upgradeBrowser(t, e)
	in := signIn{sub: "private-subject", email: "private@example.com", verified: true}
	in.query = func(q url.Values) { q.Set("code", "private-code") }
	if res := in.shared(t, p, e.client(), providerLogin, true); res.Status != 502 || res.code(t) != "oidc_failed" {
		t.Fatalf("exchange failure = %d", res.Status)
	}
	in.query = nil
	if _, err := e.pool.Exec(t.Context(), "ALTER TABLE sessions ADD CONSTRAINT refuse_insert CHECK (false)"); err != nil {
		t.Fatal(err)
	}
	if res := in.shared(t, p, e.client(), providerLogin, true); res.Status != 500 || res.code(t) != "internal" {
		t.Fatalf("storage failure = %d", res.Status)
	}
	e.server.Close()
	for _, want := range []string{"code exchange failed", "HTTP 400", "sign in identity", "SQLSTATE 23514", "POST /api/v1/oidc/results"} {
		if !contains(logs.Bytes(), want) {
			t.Errorf("log missing %q", want)
		}
	}
	if contains(logs.Bytes(), in.sub, in.email, "private-code", p.server.URL, "access_token", "id_token") {
		t.Error("private provider data logged")
	}
}

func TestSharedProviderDiscoveryFailure(t *testing.T) {
	t.Parallel()
	const issuer = "https://provider.invalid"
	e := preparedEnv(t, withOIDCIssuer(issuer))
	e.inputs.OIDCTransport = &http.Transport{
		DialContext: func(context.Context, string, string) (net.Conn, error) {
			return nil, syscall.ECONNREFUSED
		},
	}
	var logs bytes.Buffer
	e.inputs.Logger = slog.New(slog.NewJSONHandler(&logs, nil))
	upgradeBrowser(t, e)
	res := e.client().post(providerLogin, map[string]any{"provider": "keycloak", "redirect": true})
	e.server.Close()
	if res.Status != 502 || res.code(t) != "oidc_failed" || !contains(logs.Bytes(), "discovery failed") || !contains(logs.Bytes(), "connection refused") || contains(logs.Bytes(), issuer) {
		t.Fatal("expected a safe discovery failure with cause")
	}
}

func TestSharedProviderRefusals(t *testing.T) {
	t.Parallel()
	p := newFakeProvider(t)
	e := newEnv(t, withOIDC(p))
	for _, tc := range []struct {
		name   string
		claims func(map[string]any)
		query  func(url.Values)
	}{
		{"nonce", func(v map[string]any) { v["nonce"] = "other" }, nil},
		{"issuer", func(v map[string]any) { v["iss"] = "https://other.example" }, nil},
		{"audience", func(v map[string]any) { v["aud"] = "other" }, nil},
		{"expiry", func(v map[string]any) { v["exp"] = time.Now().Add(-time.Hour).Unix() }, nil},
		{"missing code", nil, func(q url.Values) { q.Del("code") }},
		{"provider error", nil, func(q url.Values) { q.Set("error", "access_denied") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := signIn{sub: "known", email: totpEmail, verified: true, claims: tc.claims, query: tc.query}
			res := in.shared(t, p, e.client(), providerLogin, true)
			if tc.query != nil {
				wantCode(t, res, 403, "oidc_refused")
			} else {
				wantCode(t, res, 502, "oidc_failed")
			}
		})
	}
	if e.count("SELECT count(*) FROM accounts") != 0 || e.count("SELECT count(*) FROM sessions") != 0 {
		t.Error("refusal created an account or session")
	}
}

func TestSharedProviderBindings(t *testing.T) {
	t.Parallel()
	p := newFakeProvider(t)
	e := newEnv(t, withOIDC(p))
	c, other := e.client(), e.client()
	in := signIn{sub: "known", email: totpEmail, verified: true}
	if res := in.shared(t, p, c, providerLogin, true); res.Status != 200 {
		t.Fatalf("login = %d", res.Status)
	}
	other.signup("other@example.com")
	wantCode(t, in.shared(t, p, other, providerLink, true), 401, "unauthorized")
	for _, path := range []string{providerLink, providerProof} {
		for _, missing := range []bool{false, true} {
			proof := in
			if path == providerLink {
				proof.sub = "new"
			}
			proof.claims = func(v map[string]any) {
				if missing {
					delete(v, "auth_time")
				} else {
					v["auth_time"] = e.clock.Now().Add(-time.Hour).Unix()
				}
			}
			wantCode(t, proof.shared(t, p, c, path, true), 502, "oidc_failed")
		}
	}
	in.before = func(browser *client) {
		for _, name := range []string{"wishlist_session", "wishlist_csrf"} {
			browser.cookies[name] = other.cookies[name]
		}
	}
	wantCode(t, in.shared(t, p, c.copy(), providerProof, true), 410, "oidc_stale")
	if e.count("SELECT count(*) FROM oidc_identities") != 1 {
		t.Error("identity links changed")
	}
}

func TestSharedProviderLimit(t *testing.T) {
	t.Parallel()
	p := newFakeProvider(t)
	e := newEnv(t, withOIDC(p), func(cfg *config.Config) { cfg.AuthAttempts = 1 })
	c := e.client()
	input := map[string]any{"provider": "keycloak", "redirect": true}
	if res := c.post(providerLogin, input); res.Status != 200 {
		t.Fatalf("first start = %d", res.Status)
	}
	wantCode(t, c.post(providerLogin, input), 429, "limited")
	e.clock.Advance(time.Minute)
	if res := c.post(providerLogin, input); res.Status != 200 {
		t.Fatalf("after window = %d", res.Status)
	}
}

const enroll = "/v1/accounts/current/totp-enrollments"

func beginSharedSetup(t *testing.T, c *client) totpAccount {
	t.Helper()
	start := c.post(enroll, map[string]string{"current_password": password})
	if start.Status != 201 {
		t.Fatalf("enrollment = %d", start.Status)
	}
	var provisioning struct {
		URI string `json:"provisioning_uri"`
	}
	start.decode(t, &provisioning)
	u, err := url.Parse(provisioning.URI)
	if err != nil {
		t.Fatal("invalid provisioning URI")
	}
	raw, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(u.Query().Get("secret"))
	if err != nil {
		t.Fatal("invalid enrollment")
	}
	return totpAccount{secret: raw}
}

func TestSharedProviderSecondFactor(t *testing.T) {
	t.Parallel()
	p := newFakeProvider(t)
	e := newEnv(t, withOIDC(p))
	c := e.client()
	owner := c.signup(totpEmail)
	in := signIn{sub: "known", email: totpEmail, verified: true}
	if res := in.shared(t, p, c, providerLink, true); res.Status != 204 {
		t.Fatalf("link = %d", res.Status)
	}
	factor := beginSharedSetup(t, c)
	confirm := c.post(enroll+"/confirm", map[string]string{"totp_code": factor.code(e)})
	if confirm.Status != 200 {
		t.Fatalf("confirmation = %d", confirm.Status)
	}
	var codes struct {
		Values []string `json:"recovery_codes"`
	}
	confirm.decode(t, &codes)
	if len(codes.Values) == 0 {
		t.Fatal("missing recovery codes")
	}
	e.clock.Advance(time.Hour)
	waitForCleanup(t, e, 0)
	for field, value := range map[string]string{"totp_code": factor.code(e), "recovery_code": codes.Values[0]} {
		browser := e.client()
		res := in.shared(t, p, browser, providerLogin, true)
		if res.Status != 202 || browser.cookies["wishlist_session"] != nil {
			t.Fatalf("factor challenge = %d", res.Status)
		}
		var v struct{ Challenge string }
		res.decode(t, &v)
		done := browser.post("/v1/sessions/complete", map[string]string{"challenge": v.Challenge, field: value})
		if done.Status != 200 || browser.cookies["wishlist_session"] == nil {
			t.Fatalf("%s completion = %d", field, done.Status)
		}
		var account struct{ ID string }
		done.decode(t, &account)
		if account.ID != owner.Id.String() {
			t.Error("wrong account")
		}
	}
}

func TestFullKeyREST(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	c.signup("ada@example.com")
	full := c.createToken("CLI", "full")
	bearer := func(key string) http.Header { return http.Header{"Authorization": {"Bearer " + key}} }
	read := func(header http.Header) int { return c.send("GET", "/me", nil, "", header).Status }
	for _, header := range []http.Header{bearer(c.createToken("reader", "read").Token), bearer(c.createToken("editor", "write").Token), {"Authorization": {""}}, {"Authorization": {"Bearer " + full.Token, "bad"}}, bearer("invalid")} {
		if read(header) != http.StatusUnauthorized {
			t.Fatal("invalid key fell back to cookie")
		}
	}
	other := e.client()
	header := bearer(full.Token)
	checkOwner := func(enrolled bool) {
		t.Helper()
		session := c.get("/me")
		key := other.send("GET", "/me", nil, "", header)
		if session.Status != 200 || key.Status != 200 {
			t.Fatalf("session and key identity status = %d, %d", session.Status, key.Status)
		}
		var want, got gen.Owner
		session.decode(t, &want)
		key.decode(t, &got)
		if want.Email != "ada@example.com" || !want.HasPassword || want.TotpEnabled != enrolled ||
			got.Id != want.Id || got.Email != want.Email || got.HasPassword != want.HasPassword || got.TotpEnabled != want.TotpEnabled {
			t.Fatalf("inconsistent owner identity or factors with enrollment = %t", enrolled)
		}
	}
	checkOwner(false)
	factor := beginSharedSetup(t, c)
	if res := c.post(enroll+"/confirm", map[string]string{"totp_code": factor.code(e)}); res.Status != 200 {
		t.Fatalf("confirmation = %d", res.Status)
	}
	checkOwner(true)
	if other.send("GET", "/mcp/refusals", nil, "", header).Status != 401 {
		t.Fatal("key opened refusal history")
	}
	if c.delete("/v1/accounts/current/api-keys/"+full.Id.String()).Status != 204 || read(header) != 401 {
		t.Fatal("revocation failed")
	}
}

func TestSharedProfileSeed(t *testing.T) {
	t.Parallel()
	p := newFakeProvider(t)
	e := newEnv(t, withOIDC(p))
	for _, fallback := range []bool{false, true} {
		sub := "structured"
		if fallback {
			sub = "fallback"
		}
		in := signIn{sub: sub, email: sub + "@example.com", verified: true, claims: func(m map[string]any) {
			m["given_name"] = 42
			m["name"] = "Full Name"
			if !fallback {
				m["family_name"] = " Last "
			}
			m["picture"] = "https://example.org/avatar?secret=value"
		}}
		login := func() *client {
			c := e.client()
			if res := in.shared(t, p, c, providerLogin, true); res.Status != 200 {
				t.Fatalf("login %d", res.Status)
			}
			return c
		}
		c := login()
		check := func(res response, last, display any) {
			t.Helper()
			var data map[string]any
			res.decode(t, &data)
			if res.Status != 200 || data["first_name"] != nil || data["last_name"] != last || data["display_name"] != display || data["picture_version"] != nil || bytes.Contains(res.Body, []byte("example.org")) {
				t.Fatal("unexpected initial or edited profile")
			}
		}
		if fallback {
			check(c.get(profilePath), nil, "Full Name")
		} else {
			check(c.get(profilePath), "Last", nil)
		}
		check(c.put(profilePath, map[string]any{"last_name": nil, "display_name": "Edited"}), nil, "Edited")
		check(login().get(profilePath), nil, "Edited")
	}
}

func TestRealmProfileImport(t *testing.T) {
	t.Parallel()
	var transfers atomic.Int32
	p := fakeIssuer(t, func(w http.ResponseWriter, r *http.Request) {
		transfers.Add(1)
		if r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" {
			t.Error("credential sent to picture endpoint")
		}
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(picturetest.PNG(2, 2))
	})
	e := preparedEnv(t, withOIDC(p), withRequired("groups", "members"))
	var logs bytes.Buffer
	e.inputs.Logger = slog.New(slog.NewJSONHandler(&logs, nil))
	e.inputs.OIDCTransport = p.server.Client().Transport
	roots := x509.NewCertPool()
	roots.AddCert(p.server.Certificate())
	e.inputs.AvatarOptions = preview.Options{Allow: func(a netip.Addr) bool { return a.IsLoopback() }, RootCAs: roots}
	upgradeBrowser(t, e)
	picture := p.server.URL + "/private-avatar.png"
	seed := func(m map[string]any) { m["picture"] = picture }
	in := signIn{sub: "new", email: totpEmail, verified: true, claims: seed}
	check := func(res response, status int, count int32) {
		t.Helper()
		if res.Status != status || transfers.Load() != count || contains(res.Body, "private-avatar.png") {
			t.Fatalf("status %d, transfers %d", res.Status, transfers.Load())
		}
	}
	for _, field := range []string{"nonce", "iss", "aud"} {
		bad := in
		bad.claims = func(m map[string]any) { seed(m); m[field] = "wrong" }
		check(bad.shared(t, p, e.client(), providerLogin, true), 502, 0)
	}
	wrongState := in
	wrongState.query = func(q url.Values) { q.Set("state", "wrong") }
	check(wrongState.shared(t, p, e.client(), providerLogin, true), 410, 0)
	check(in.shared(t, p, e.client(), providerLogin, false), 403, 0)
	unverified := in
	unverified.verified = false
	check(unverified.shared(t, p, e.client(), providerLogin, true), 403, 0)
	c := e.client()
	first := in
	first.before = func(*client) {
		if transfers.Load() != 0 {
			t.Fatal("transfer before redemption")
		}
	}
	check(first.shared(t, p, c, providerLogin, true), 200, 1)
	methods := c.get("/v1/accounts/current/sign-in-methods")
	check(methods, 200, 1)
	if !contains(methods.Body, p.server.URL+"/account") {
		t.Fatal("missing realm account link")
	}
	var profile struct {
		ID      string `json:"account_id"`
		Version string `json:"picture_version"`
	}
	res := c.get(profilePath)
	check(res, 200, 1)
	res.decode(t, &profile)
	if profile.Version == "" {
		t.Fatal("missing picture version")
	}
	path := "/v1/accounts/" + profile.ID + "/pictures/" + profile.Version
	image := c.get(path)
	check(image, 200, 1)
	if _, err := jpeg.Decode(bytes.NewReader(image.Body)); err != nil || image.Header.Get("Cache-Control") != "private, no-cache" {
		t.Fatal("expected private JPEG")
	}
	other := e.client()
	other.signup("other@example.com")
	profileRefusal(t, other.get(path), 404, "missing")
	profileRefusal(t, e.client().get(path), 401, "unauthorized")
	linked := in
	linked.sub = "another"
	check(linked.shared(t, p, c, providerLink, true), 204, 1)
	check(in.shared(t, p, c, providerProof, true), 202, 1)
	check(c.delete(avatarPath), 200, 1)
	next := e.client()
	check(in.shared(t, p, next, providerLogin, true), 200, 1)
	profileRefusal(t, next.get(path), 404, "missing")
	res = next.get(profilePath)
	check(res, 200, 1)
	var after struct {
		Version *string `json:"picture_version"`
	}
	res.decode(t, &after)
	if after.Version != nil {
		t.Fatal("picture restored on login")
	}
	e.server.Close()
	if contains(logs.Bytes(), "private-avatar.png") {
		t.Fatal("picture URL logged")
	}
}

func TestSeparateAPISession(t *testing.T) {
	t.Parallel()
	c := newEnv(t, separateAPI).client()
	signup := c.post("/v1/accounts", map[string]string{"email": "owner@example.test", "password": password})
	proof := signup.Header.Get("X-CSRF-Token")
	if signup.Status != 201 || proof == "" || proof != c.cookies["wishlist_csrf"].Value {
		t.Fatal("missing sign-up proof")
	}
	if res := c.get("/me"); res.Status != 200 || res.Header.Get("X-CSRF-Token") != proof {
		t.Fatal("session proof changed")
	}
	c.noCSRF = true
	if c.post("/lists", map[string]string{"title": "Test"}).Status != 403 {
		t.Fatal("accepted missing proof")
	}
	if res := c.send(http.MethodPost, "/lists", strings.NewReader("{}"), "application/json", http.Header{"X-Csrf-Token": {"wrong"}}); res.Status != 403 {
		t.Fatal("accepted wrong proof")
	}
	c.noCSRF = false
	c.origin = "https://elsewhere.example"
	if res := c.delete("/v1/sessions/current"); res.Status != 403 || res.Header.Values("X-CSRF-Token") != nil {
		t.Fatal("foreign origin")
	}
	c.origin = origin
	if res := c.delete("/v1/sessions/current"); res.Status != 204 || len(res.Header.Values("X-CSRF-Token")) != 1 || res.Header.Get("X-CSRF-Token") != "" {
		t.Fatal("sign-out did not clear the proof")
	}
}
