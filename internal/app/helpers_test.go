// SPDX-License-Identifier: Apache-2.0

package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ostendorf-cloud/accounts-go"

	"github.com/ostendorf-cloud/my-wishes/internal/api/gen"
	"github.com/ostendorf-cloud/my-wishes/internal/app"
	"github.com/ostendorf-cloud/my-wishes/internal/config"
	"github.com/ostendorf-cloud/my-wishes/internal/db"
	"github.com/ostendorf-cloud/my-wishes/internal/db/dbtest"
	"github.com/ostendorf-cloud/my-wishes/internal/httpserver"
	"github.com/ostendorf-cloud/my-wishes/internal/owner"
	"github.com/ostendorf-cloud/my-wishes/internal/picture"
	"github.com/ostendorf-cloud/my-wishes/internal/preview"
)

func TestMain(m *testing.M) {
	os.Exit(dbtest.Run(m))
}

const origin = "http://localhost:3000"

// testTOTPKey is the base64 of 32 bytes. A made-up key for tests.
//
//nolint:gosec // Not a credential.
const testTOTPKey config.Secret = "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8="

// clock is a clock a test can move.
type clock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *clock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

// env is a running API on a fresh database.
type env struct {
	inputs   app.Options
	prepared bool
	t        *testing.T
	server   *httptest.Server
	clock    *clock
	metrics  *httpserver.Metrics
	// dbURL is the database of the API, for a test that looks at rows no operation shows.
	dbURL string
	pool  *pgxpool.Pool
	app   *app.App
}

type option func(*config.Config)

// newEnv starts the API with pictures off.
func newEnv(t *testing.T, opts ...option) *env { return newEnvWithPictures(t, nil, opts...) }

// newEnvWithPictures starts the API with the given object store. A nil store turns pictures off.
func newEnvWithPictures(t *testing.T, pictures picture.Store, opts ...option) *env {
	t.Helper()
	return newEnvFull(t, nil, pictures, opts...)
}

// fakePreviewer answers a preview with what a test sets, and counts the calls.
type fakePreviewer struct {
	mu      sync.Mutex
	result  preview.Result
	err     error
	calls   int
	lastURL string
	// picture and pictureErr answer FetchPicture.
	picture    []byte
	pictureErr error
}

func (f *fakePreviewer) FetchPicture(_ context.Context, rawURL string, limit int64) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	f.lastURL = rawURL
	if f.pictureErr == nil && int64(len(f.picture)) > limit {
		return nil, preview.ErrFetch
	}
	return f.picture, f.pictureErr
}

func (f *fakePreviewer) Fetch(_ context.Context, rawURL string) (preview.Result, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	f.lastURL = rawURL
	return f.result, f.err
}

// newEnvWith is newEnv with a previewer in place of the real client.
func newEnvWith(t *testing.T, previewer owner.Previewer, opts ...option) *env {
	t.Helper()
	return newEnvFull(t, previewer, nil, opts...)
}

// newEnvFull starts the API with a previewer and an object store. Either may be nil.
func newEnvFull(t *testing.T, previewer owner.Previewer, pictures picture.Store, opts ...option) *env {
	t.Helper()
	return buildEnv(t, false, previewer, pictures, opts...)
}

func preparedEnv(t *testing.T, opts ...option) *env {
	t.Helper()
	return buildEnv(t, true, nil, nil, opts...)
}

func buildEnv(t *testing.T, prepared bool, previewer owner.Previewer, pictures picture.Store, opts ...option) *env {
	t.Helper()
	return buildMailEnv(t, prepared, previewer, pictures, nil, opts...)
}

func buildMailEnv(t *testing.T, prepared bool, previewer owner.Previewer, pictures picture.Store, sender accounts.Mail, opts ...option) *env {
	t.Helper()
	url := dbtest.NewMigrated(t)
	pool, err := db.Connect(t.Context(), url)
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	t.Cleanup(pool.Close)

	cfg := config.Config{
		AllowedOrigins:  []string{origin},
		AllowedHosts:    []string{"127.0.0.1"},
		InsecureCookies: true,
		SessionTTL:      time.Hour,
		AuthAttempts:    100,
		AuthWindow:      time.Minute,
		GuestWrites:     100,
		GuestWindow:     time.Minute,
		TOTPKey:         testTOTPKey,
		SignupEnabled:   true,
	}
	for _, o := range opts {
		o(&cfg)
	}
	clk := &clock{now: time.Date(2027, 1, 2, 3, 4, 5, 0, time.UTC)}
	metrics := httpserver.NewMetrics()
	inputs := app.Options{
		Mail:   sender,
		Config: cfg, Pool: pool, Logger: slog.New(slog.DiscardHandler), Metrics: metrics, Pictures: pictures, Now: clk.Now,
		Previewer: previewer,
	}
	var a *app.App
	if prepared {
		a, err = app.NewPrepared(inputs)
	} else {
		if err := db.Cutover(t.Context(), url, inputs.Logger, nil); err != nil {
			t.Fatal(err)
		}
		a, err = app.New(t.Context(), inputs)
	}
	if err != nil {
		t.Fatalf("app.New: %v", err)
	}
	srv := httptest.NewServer(a.Handler)
	t.Cleanup(srv.Close)
	return &env{inputs: inputs, prepared: prepared, t: t, server: srv, clock: clk, metrics: metrics, pool: pool, dbURL: url, app: a}
}

func separateAPI(cfg *config.Config) {
	cfg.APIURL = "https://api.wishes.test"
	if cfg.OIDC.Issuer != "" {
		cfg.OIDC.RedirectURL = cfg.APIURL + "/auth/oidc/callback"
	}
}

func (e *env) apiBase() string {
	if e.inputs.Config.APIURL != "" {
		return e.server.URL
	}
	return e.server.URL + "/api"
}

func (e *env) setHost(r *http.Request) {
	if e.inputs.Config.APIURL != "" {
		r.Host = "api.wishes.test"
	}
}

// client is a browser: it keeps cookies and sends the CSRF token and the Origin header on its own.
type client struct {
	env     *env
	cookies map[string]*http.Cookie
	// origin is the Origin header of writing requests. Empty means the allowed one.
	origin string
	// noCSRF leaves the CSRF header out.
	noCSRF bool
}

func (e *env) client() *client { return &client{env: e, cookies: map[string]*http.Cookie{}} }

// response is an answer with its body read.
type response struct {
	Status int
	Header http.Header
	Body   []byte
}

func (r response) decode(t *testing.T, v any) {
	t.Helper()
	if err := json.Unmarshal(r.Body, v); err != nil {
		t.Fatalf("decode %q: %v", r.Body, err)
	}
}

func (r response) code(t *testing.T) gen.ErrorCode {
	t.Helper()
	var p gen.Problem
	r.decode(t, &p)
	return p.Code
}

func (c *client) do(method, path string, body any) response {
	c.env.t.Helper()
	var reader io.Reader
	contentType := ""
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			c.env.t.Fatalf("marshal: %v", err)
		}
		reader = bytes.NewReader(raw)
		contentType = "application/json"
	}
	return c.send(method, path, reader, contentType, nil)
}

// send sends one request. header is added to it.
func (c *client) send(method, path string, reader io.Reader, contentType string, header http.Header) response {
	c.env.t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), method, c.env.apiBase()+path, reader)
	if err != nil {
		c.env.t.Fatalf("request: %v", err)
	}
	c.env.setHost(req)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	for name, values := range header {
		req.Header[name] = values
	}
	if method != http.MethodGet || c.env.inputs.Config.APIURL != "" {
		o := c.origin
		if o == "" {
			o = origin
		}
		req.Header.Set("Origin", o)
	}
	for _, ck := range c.cookies {
		req.AddCookie(&http.Cookie{Name: ck.Name, Value: ck.Value}) //nolint:gosec // A test client sends the cookie it got; the attributes are the server's.
	}
	if ck, ok := c.cookies["wishlist_csrf"]; ok && !c.noCSRF {
		req.Header.Set("X-CSRF-Token", ck.Value)
	}
	res, err := noRedirects.Do(req)
	if err != nil {
		c.env.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		c.env.t.Fatalf("read body: %v", err)
	}
	for _, ck := range res.Cookies() {
		if ck.MaxAge < 0 {
			delete(c.cookies, ck.Name)
		} else {
			c.cookies[ck.Name] = ck
		}
	}
	return response{Status: res.StatusCode, Header: res.Header, Body: raw}
}

// putRaw sends a raw body, as the upload of a picture does.
func (c *client) putRaw(path, contentType string, body []byte) response {
	c.env.t.Helper()
	return c.send(http.MethodPut, path, bytes.NewReader(body), contentType, nil)
}

// getWith sends a GET request with extra headers.
func (c *client) getWith(path string, header http.Header) response {
	c.env.t.Helper()
	return c.send(http.MethodGet, path, nil, "", header)
}

func (c *client) get(path string) response          { return c.do(http.MethodGet, path, nil) }
func (c *client) post(path string, b any) response  { return c.do(http.MethodPost, path, b) }
func (c *client) put(path string, b any) response   { return c.do(http.MethodPut, path, b) }
func (c *client) patch(path string, b any) response { return c.do(http.MethodPatch, path, b) }
func (c *client) delete(path string) response       { return c.do(http.MethodDelete, path, nil) }

// noRedirects hands a redirect of the API to the test instead of following it.
var noRedirects = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

const password = "correct horse battery"

// signup signs a new owner up and returns the owner.
func (c *client) signup(email string) gen.Owner {
	c.env.t.Helper()
	path := "/v1/accounts"
	if c.env.prepared {
		path = "/auth/signup"
	}
	res := c.post(path, map[string]string{"email": email, "password": password})
	if res.Status != http.StatusCreated {
		c.env.t.Fatalf("signup %s = %d %s", email, res.Status, res.Body)
	}
	var o gen.Owner
	res.decode(c.env.t, &o)
	return o
}

func (c *client) createList(title string) gen.List {
	c.env.t.Helper()
	res := c.post("/lists", map[string]any{"title": title})
	if res.Status != http.StatusCreated {
		c.env.t.Fatalf("create list = %d %s", res.Status, res.Body)
	}
	var l gen.List
	res.decode(c.env.t, &l)
	return l
}

func (c *client) createWish(list gen.List, body map[string]any) gen.Wish {
	c.env.t.Helper()
	res := c.post("/lists/"+list.Id.String()+"/wishes", body)
	if res.Status != http.StatusCreated {
		c.env.t.Fatalf("create wish = %d %s", res.Status, res.Body)
	}
	var w gen.Wish
	res.decode(c.env.t, &w)
	return w
}

func (c *client) share(list gen.List) string {
	c.env.t.Helper()
	res := c.post("/lists/"+list.Id.String()+"/share", nil)
	if res.Status != http.StatusOK {
		c.env.t.Fatalf("share = %d %s", res.Status, res.Body)
	}
	var l gen.List
	res.decode(c.env.t, &l)
	if l.ShareToken == nil {
		c.env.t.Fatal("share gave no token")
	}
	return *l.ShareToken
}

// counter reads the value of a counter without labels.
func (e *env) counter(name string) float64 {
	e.t.Helper()
	families, err := e.metrics.Registry().Gather()
	if err != nil {
		e.t.Fatalf("gather: %v", err)
	}
	for _, f := range families {
		if f.GetName() == name {
			return f.GetMetric()[0].GetCounter().GetValue()
		}
	}
	e.t.Fatalf("no metric %s", name)
	return 0
}

// labeled reads the value of a counter with one label.
func (e *env) labeled(name, label, value string) float64 { //nolint:unparam // One counter has a label today.
	e.t.Helper()
	families, err := e.metrics.Registry().Gather()
	if err != nil {
		e.t.Fatalf("gather: %v", err)
	}
	for _, f := range families {
		if f.GetName() != name {
			continue
		}
		for _, m := range f.GetMetric() {
			for _, l := range m.GetLabel() {
				if l.GetName() == label && l.GetValue() == value {
					return m.GetCounter().GetValue()
				}
			}
		}
	}
	e.t.Fatalf("no metric %s{%s=%q}", name, label, value)
	return 0
}

func contains(body []byte, parts ...string) bool {
	text := strings.ToLower(string(body))
	for _, p := range parts {
		if strings.Contains(text, strings.ToLower(p)) {
			return true
		}
	}
	return false
}
