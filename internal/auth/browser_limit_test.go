// SPDX-License-Identifier: Apache-2.0

package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ostendorf-cloud/my-wishes/internal/reqctx"
)

func TestAccountAllowance(t *testing.T) {
	t.Parallel()
	now := time.Unix(0, 0)
	clock := func() time.Time { return now }
	allow := accountAllowance(Options{Limiter: NewLimiter(1, time.Minute, clock), Now: clock})
	const verify = "/v1/accounts/current/email-confirmation"
	for _, tc := range []struct {
		name, path, client, key string
		want                    bool
	}{
		{"first", verify, "192.0.2.1", "a", true},
		{"client limit", verify, "192.0.2.1", "b", false},
		{"second", verify, "192.0.2.2", "a", true},
		{"third", verify, "192.0.2.3", "a", true},
		{"recipient limit", verify, "192.0.2.4", "a", false},
		{"login", "/v1/sessions", "192.0.2.5", "a", true},
		{"other recipient", verify, "192.0.2.6", "b", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, tc.path, nil)
			r.RemoteAddr = tc.client + ":1234"
			if allow(reqctx.With(t.Context(), httptest.NewRecorder(), r), tc.key) != tc.want {
				t.Errorf("want allowed = %t", tc.want)
			}
		})
	}
	now = now.Add(15 * time.Minute)
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, verify, nil)
	if !allow(reqctx.With(t.Context(), httptest.NewRecorder(), r), "a") {
		t.Error("confirmation still limited after the window ended")
	}
}
