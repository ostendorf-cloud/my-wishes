// SPDX-License-Identifier: Apache-2.0

package httpserver_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ostendorf-cloud/my-wishes/internal/httpserver"
)

func TestPublicAPI(t *testing.T) {
	const app = "https://app.example.com"
	const api = "https://api.example.com"
	const name = "__Host-wishlist_csrf"
	accounts := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Vary", "Cookie")
		switch r.URL.Path {
		case "/v1/sessions":
			http.SetCookie(w, &http.Cookie{Name: name, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, Value: "new", MaxAge: 3600, Expires: time.Unix(1, 0)})
		case "/v1/sessions/current":
			http.SetCookie(w, &http.Cookie{Name: name, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: -1})
		}
		w.WriteHeader(http.StatusNoContent)
	})
	h, err := httpserver.New(httpserver.Options{APIURL: api, AllowedHosts: []string{"app.example.com"}, AllowedOrigins: []string{app}, CSRFCookie: name, Accounts: accounts, MCP: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusUnauthorized) })})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		url, origin string
		status      int
		proof       string
	}{
		{api + "/v1/sessions", app, 204, "new"},
		{api + "/v1/sessions/current", app, 204, ""},
		{api + "/v1/accounts/current/profile", app, 204, "old"},
		{api + "/v1/sessions", "", 204, ""},
		{api + "/v1/sessions", "https://foreign.example", 204, ""},
		{api + "/api/me", app, 410, "old"},
		{app + "/api/me", app, 410, "old"},
		{api + "/mcp", "", 401, ""},
		{"https://unknown.example/me", "", 421, ""},
	} {
		t.Run(tc.url+tc.origin, func(t *testing.T) {
			r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, tc.url, nil)
			if tc.origin != "" {
				r.Header.Set("Origin", tc.origin)
			}
			r.AddCookie(&http.Cookie{Name: name, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, Value: "old"})
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.status || w.Header().Get("X-CSRF-Token") != tc.proof || (w.Header().Values("X-CSRF-Token") != nil) != (tc.origin == app) {
				t.Errorf("status %d or CSRF mismatch", w.Code)
			}
			if tc.origin == app && !strings.Contains(w.Header().Get("Access-Control-Expose-Headers"), "X-CSRF-Token") {
				t.Error("proof hidden from app")
			}
			if tc.origin == app && !strings.Contains(strings.Join(w.Header().Values("Vary"), ","), "Origin") {
				t.Error("Vary lost Origin")
			}
			if tc.status == 410 && (!strings.Contains(w.Body.String(), "api_moved") || !strings.Contains(w.Body.String(), api) || w.Header().Get("X-Request-ID") == "" || w.Header().Get("X-Content-Type-Options") != "nosniff") {
				t.Error("missing api_moved")
			}
		})
	}
}
