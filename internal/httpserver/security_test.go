// SPDX-License-Identifier: Apache-2.0

package httpserver

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/ostendorf-cloud/my-wishes/internal/api/gen"
	"github.com/ostendorf-cloud/my-wishes/internal/auth"
	"github.com/ostendorf-cloud/my-wishes/internal/problem"
)

func TestOwnerSecurityAlternatives(t *testing.T) {
	spec, err := gen.GetSpec()
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		n := 0
		requirements := securityOf(spec)
		for path, item := range spec.Paths.Map() {
			for method, op := range item.Operations() {
				req := requirements[op.OperationID]
				if req.invalid {
					t.Errorf("unknown security %s", path)
				}
				if req.bearer {
					n++
					switch path {
					case "/me", "/lists", "/lists/{list_id}", "/lists/{list_id}/share", "/lists/{list_id}/export-pdf", "/lists/{list_id}/wishes", "/lists/{list_id}/comments", "/wishes/{wish_id}", "/wishes/{wish_id}/picture", "/wishes/{wish_id}/picture-link", "/comments/{comment_id}", "/comments/{comment_id}/answers", "/wish-previews", "/images/{image_id}":
					default:
						t.Errorf("unexpected bearer on %s", path)
					}
					if !req.session || req.csrf != (method != "GET") {
						t.Errorf("cookie security %s %s", method, path)
					}
					slices.Reverse(*op.Security)
				}
			}
		}
		if n != 22 {
			t.Fatalf("got %d bearer routes", n)
		}
	}
}

type credentialProbe struct{ gen.StrictServerInterface }

func (credentialProbe) Authenticate(context.Context, *http.Request) (auth.Session, error) {
	return auth.Session{Email: "cookie"}, nil
}

func (credentialProbe) CheckCSRF(r *http.Request, _ auth.Session) error {
	if r.Header.Get("X-CSRF-Token") != "valid" {
		return problem.ErrForbidden
	}
	return nil
}

func (credentialProbe) CreateList(ctx context.Context, _ gen.CreateListRequestObject) (gen.CreateListResponseObject, error) {
	s, ok := auth.SessionFrom(ctx)
	if !ok {
		return nil, ErrInternal
	}
	return gen.CreateList201JSONResponse{Title: s.Email}, nil
}

func TestOriginAndCredentialSelection(t *testing.T) {
	const origin = "https://example.com"
	opts := Options{API: credentialProbe{}, Sessions: credentialProbe{}, Metrics: NewMetrics(), AllowedHosts: []string{"example.com"}, AllowedOrigins: []string{origin}}
	opts.RESTKey = func(_ context.Context, r *http.Request) (auth.Session, error) {
		if r.Header.Get("Authorization") != "valid" {
			return auth.Session{}, problem.ErrUnauthenticated
		}
		return auth.Session{Email: "key"}, nil
	}
	handler, err := New(opts)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		path, origin, key, csrf string
		status                  int
		title                   string
	}{
		{"/lists", "", "valid", "", 201, "key"},
		{"/lists", origin, "valid", "valid", 201, "key"},
		{"/lists", "https://other.example", "valid", "", 403, ""},
		{"/lists", origin, "", "valid", 401, ""},
		{"/lists", origin, "wrong", "valid", 401, ""},
		{"/lists", origin, "absent", "valid", 201, "cookie"},
		{"/lists", origin, "absent", "", 403, ""},
		{"/lists", "", "absent", "valid", 403, ""},
		{"/tokens", "", "valid", "", 403, ""},
		{"/v1/accounts/current/api-keys", "", "valid", "", 403, ""},
	} {
		r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, origin+"/api"+test.path, strings.NewReader(`{"title":"probe"}`))
		r.Header.Set("Content-Type", "application/json")
		if test.key != "absent" {
			r.Header.Set("Authorization", test.key)
		}
		if test.origin != "" {
			r.Header.Set("Origin", test.origin)
		}
		r.Header.Set("X-CSRF-Token", test.csrf)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != test.status || !strings.Contains(w.Body.String(), test.title) {
			t.Errorf("%+v got %d %s", test, w.Code, w.Body.String())
		}
	}
}
