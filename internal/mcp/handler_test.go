// SPDX-License-Identifier: Apache-2.0

package mcp_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ostendorf-cloud/my-wishes/internal/api/gen"
	"github.com/ostendorf-cloud/my-wishes/internal/auth"
	"github.com/ostendorf-cloud/my-wishes/internal/httpserver"
	"github.com/ostendorf-cloud/my-wishes/internal/mcp"
	"github.com/ostendorf-cloud/my-wishes/internal/problem"
)

// oneKey knows a single API key.
type oneKey string

func (k oneKey) AuthenticateToken(_ context.Context, r *http.Request) (auth.Session, auth.TokenInfo, error) {
	if r.Header.Get("Authorization") != "Bearer "+string(k) {
		return auth.Session{}, auth.TokenInfo{}, problem.ErrUnauthenticated
	}
	return auth.Session{}, auth.TokenInfo{Scope: auth.ScopeRead}, nil
}

// The test server listens on a loopback address, as behind a reverse proxy on the same machine.
func TestHandlerAcceptsOnlyConfiguredHostsOnLoopback(t *testing.T) {
	t.Parallel()
	const app = "https://app.wishes.test"
	for _, tc := range []struct {
		name, apiURL, host, path, origin string
		status                           int
		title                            string
	}{
		{"API host", "https://api.wishes.test", "api.wishes.test", "/mcp", "", http.StatusOK, ""},
		{"API host from the app", "https://api.wishes.test", "api.wishes.test", "/mcp", app, http.StatusOK, ""},
		{"API host from a foreign page", "https://api.wishes.test", "api.wishes.test", "/mcp", "https://evil.example", http.StatusForbidden, problem.ErrOriginNotAllowed.Title},
		{"unknown host beside an API host", "https://api.wishes.test", "evil.example", "/mcp", "", http.StatusMisdirectedRequest, problem.ErrHostNotAllowed.Title},
		{"one host", "", "app.wishes.test", "/api/mcp", "", http.StatusOK, ""},
		{"unknown host beside one host", "", "evil.example", "/api/mcp", "", http.StatusMisdirectedRequest, problem.ErrHostNotAllowed.Title},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			h, err := httpserver.New(httpserver.Options{
				Metrics: httpserver.NewMetrics(), APIURL: tc.apiURL, AllowedHosts: []string{"app.wishes.test"}, AllowedOrigins: []string{app},
				MCP: mcp.NewServer(mcp.Options{}).Handler(oneKey("key"), httpserver.WriteProblem),
			})
			if err != nil {
				t.Fatal(err)
			}
			srv := httptest.NewServer(h)
			t.Cleanup(srv.Close)
			req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, srv.URL+tc.path, strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
			if err != nil {
				t.Fatal(err)
			}
			req.Host = tc.host
			req.Header.Set("Authorization", "Bearer key")
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Accept", "application/json, text/event-stream")
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			res, err := srv.Client().Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = res.Body.Close() }()
			if res.StatusCode != tc.status {
				t.Fatalf("status = %d, want %d", res.StatusCode, tc.status)
			}
			if tc.status != http.StatusOK {
				var refusal gen.Problem
				if err := json.NewDecoder(res.Body).Decode(&refusal); err != nil || refusal.Title != tc.title {
					t.Errorf("refusal = %+v, %v, want the title %q", refusal, err, tc.title)
				}
				return
			}
			var answer struct {
				Result struct {
					Tools []struct{ Name string } `json:"tools"`
				} `json:"result"`
			}
			if err := json.NewDecoder(res.Body).Decode(&answer); err != nil || len(answer.Result.Tools) == 0 {
				t.Errorf("tools = %+v, %v, want the read tools", answer, err)
			}
		})
	}
}
