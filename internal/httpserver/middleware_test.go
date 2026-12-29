// SPDX-License-Identifier: Apache-2.0

package httpserver

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/ostendorf-cloud/my-wishes/internal/picture"
)

func TestBodyLimit(t *testing.T) {
	t.Parallel()
	tests := []struct {
		method, path string
		want         int64
	}{
		{http.MethodPut, "/api/v1/accounts/current/profile/picture", 5<<20 + 1},
		{http.MethodDelete, "/api/v1/accounts/current/profile/picture", MaxBodyBytes},
		{http.MethodPut, "/api/v1/accounts/current/profile", MaxBodyBytes},
		{http.MethodPut, "/api/wishes/019a0000-0000-7000-8000-000000000000/picture", picture.MaxBytes + 1},
		{http.MethodPost, "/api/wishes/019a0000-0000-7000-8000-000000000000/picture", MaxBodyBytes},
		{http.MethodPatch, "/api/wishes/019a0000-0000-7000-8000-000000000000", MaxBodyBytes},
		{http.MethodPut, "/api/wishes/019a0000-0000-7000-8000-000000000000", MaxBodyBytes},
		{http.MethodPut, "/api/wishes//picture", MaxBodyBytes},
		{http.MethodPut, "/api/wishes/a/b/picture", MaxBodyBytes},
		{http.MethodPut, "/api/lists/019a0000-0000-7000-8000-000000000000/picture", MaxBodyBytes},
		{http.MethodPut, "/wishes/019a0000-0000-7000-8000-000000000000/picture", MaxBodyBytes},
		{http.MethodPut, "/api/shared/token/wishes/019a0000-0000-7000-8000-000000000000/reservation", MaxBodyBytes},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			t.Parallel()
			var limit int64
			h := bodyLimitMiddleware()(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				// Read until the reader refuses: the size of the refusal is the limit.
				buf := make([]byte, 1<<10)
				for {
					n, err := r.Body.Read(buf)
					limit += int64(n)
					if err != nil {
						return
					}
				}
			}))
			req := httptest.NewRequestWithContext(t.Context(), tt.method, tt.path, bytes.NewReader(make([]byte, 7<<20)))
			h.ServeHTTP(httptest.NewRecorder(), req)
			if limit != tt.want {
				t.Fatalf("read %d bytes, want the limit %d", limit, tt.want)
			}
		})
	}
}

func TestAccountPatternsMatchContract(t *testing.T) {
	t.Parallel()
	spec, err := openapi3.NewLoader().LoadFromFile("../../api/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for path, item := range spec.Paths.Map() {
		if strings.HasPrefix(path, "/v1/") {
			for method := range item.Operations() {
				want = append(want, method+" "+APIBasePath+path)
			}
		}
	}
	got := slices.Clone(accountPatterns)
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("account routes = %v, want %v", got, want)
	}
}

func TestContributingAccountRoutes(t *testing.T) {
	t.Parallel()
	guide, err := os.ReadFile("../../CONTRIBUTING.md")
	if err != nil {
		t.Fatal(err)
	}
	operation := regexp.MustCompile(`([A-Z]+) (/[^ ,|]+)`)
	rows := regexp.MustCompile(`(?m)^\| [A-Z]+ /[^|]+\| ([^|]+)\|$`).FindAllSubmatch(guide, -1)
	if len(rows) == 0 {
		t.Fatal("no account migration table in CONTRIBUTING.md")
	}
	for _, row := range rows {
		matches := operation.FindAllStringSubmatch(string(row[1]), -1)
		if len(matches) != strings.Count(string(row[1]), "/v1/") || len(matches) == 0 {
			t.Errorf("expected full methods and paths in %s", row[0])
		}
		for _, match := range matches {
			if !slices.Contains(accountPatterns, match[1]+" "+APIBasePath+match[2]) {
				t.Errorf("unregistered account route in CONTRIBUTING.md: %s", match[0])
			}
		}
	}
}
