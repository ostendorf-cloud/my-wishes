// SPDX-License-Identifier: Apache-2.0

package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/ostendorf-cloud/accounts-go"

	"github.com/ostendorf-cloud/my-wishes/internal/db"
	"github.com/ostendorf-cloud/my-wishes/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/my-wishes/internal/db/sqlcgen/shared"
	"github.com/ostendorf-cloud/my-wishes/internal/reqctx"
)

type accountClock func() time.Time

func (c accountClock) Now() time.Time { return c() }

// BrowserAccounts shares an account service across browser, REST and MCP requests.
type BrowserAccounts struct {
	http.Handler
	OwnerSessions
	MCPKeys
}

// NewBrowserAccounts requires the import before enabling authentication or cleanup.
func NewBrowserAccounts(ctx context.Context, opts Options, origin string, deletion accounts.DeletionConfig) (*BrowserAccounts, error) {
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.Logger == nil || opts.Limiter == nil {
		return nil, errors.New("account handling requires a logger and limiter")
	}
	box, err := NewSecretBox(opts.TOTPKey)
	if err != nil {
		return nil, err
	}
	if err := db.RequireAccounts(ctx, opts.DB); err != nil {
		return nil, err
	}
	if err := db.CheckAccountKey(ctx, opts.DB, box); err != nil {
		return nil, err
	}
	clock := accountClock(opts.Now)
	allow := func(ctx context.Context, _ string) bool {
		r := reqctx.Request(ctx)
		if r == nil {
			return false
		}
		ok, _ := opts.Limiter.Allow("accounts:" + ClientKey(r, opts.ClientIPHeader))
		return ok
	}
	svc, err := NewAccounts(opts.DB, clock, opts.Cookies.SessionTTL, opts.TOTPKey, opts.SignupEnabled, allow)
	if err != nil {
		return nil, err
	}
	svc, err = svc.WithDeletion(deletion)
	if err != nil {
		return nil, fmt.Errorf("enable account deletion: %w", err)
	}
	h, err := svc.Handler(origin, opts.Cookies.SessionName(), opts.Cookies.CSRFName())
	if err != nil {
		return nil, fmt.Errorf("build account handler: %w", err)
	}
	if opts.OIDC != nil {
		if opts.OIDC.AppOrigin != origin || opts.OIDC.RedirectURL != origin+"/api"+providerCallback {
			return nil, errors.New("provider callback must use the app origin")
		}
		h, err = withProvider(h, opts, box, allow)
		if err != nil {
			return nil, err
		}
	}
	return &BrowserAccounts{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodGet {
				switch r.URL.Path {
				case "/auth/signup":
					providerJSON(w, http.StatusOK, map[string]bool{"enabled": opts.SignupEnabled})
					return
				case "/auth/oidc":
					settings := map[string]any{"enabled": opts.OIDC != nil}
					if opts.OIDC != nil {
						settings["name"] = opts.OIDC.Name
					}
					providerJSON(w, http.StatusOK, settings)
					return
				}
			}
			h.ServeHTTP(w, r.WithContext(reqctx.With(r.Context(), w, r)))
		}),
		OwnerSessions: OwnerSessions{Cookies: opts.Cookies, Pool: opts.DB, Clock: clock},
		MCPKeys:       MCPKeys{Accounts: svc, Options: opts},
	}, nil
}

// RunCleanup handles deferred deletions immediately and on each subsequent tick.
func (b *BrowserAccounts) RunCleanup(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	q := sqlcgen.New(b.Pool)
	live := shared.New(b.Pool)
	for ctx.Err() == nil {
		now := b.Clock.Now()
		if err := live.DeleteExpiredSessions(ctx, now); err != nil && ctx.Err() == nil {
			b.Options.Logger.ErrorContext(ctx, "delete expired sessions", "error", err)
		}
		if _, err := q.DeleteExpiredSessions(ctx, now); err != nil && ctx.Err() == nil {
			b.Options.Logger.ErrorContext(ctx, "delete expired legacy sessions", "error", err)
		}
		if err := b.Accounts.RunPendingDeletions(ctx); err != nil && ctx.Err() == nil {
			b.Options.Logger.ErrorContext(ctx, "clean up deleted accounts", "error", err)
		}
		if _, err := q.DeleteOldMcpRefusals(ctx, b.Clock.Now().Add(-refusalRetention)); err != nil && ctx.Err() == nil {
			b.Options.Logger.ErrorContext(ctx, "delete old refused calls", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
