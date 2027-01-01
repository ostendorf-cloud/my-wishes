// SPDX-License-Identifier: Apache-2.0

package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/ostendorf-cloud/accounts-go"

	"github.com/ostendorf-cloud/my-wishes/internal/accountmail"
	"github.com/ostendorf-cloud/my-wishes/internal/db"
	"github.com/ostendorf-cloud/my-wishes/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/my-wishes/internal/db/sqlcgen/shared"
	"github.com/ostendorf-cloud/my-wishes/internal/reqctx"
)

type accountClock func() time.Time

func (c accountClock) Now() time.Time { return c() }

// BrowserAccounts shares an account service across browser, REST and MCP requests.
type BrowserAccounts struct {
	workers *accountmail.Workers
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
	allow := accountAllowance(opts)
	svc, err := NewAccounts(opts, clock, allow)
	if err != nil {
		return nil, err
	}
	workers := new(accountmail.Workers)
	if opts.Mail != nil {
		svc, err = svc.WithMail(accounts.MailConfig{Mail: opts.Mail, Submit: workers.Submit})
		if err != nil {
			return nil, fmt.Errorf("enable mailbox verification: %w", err)
		}
	}
	svc, err = svc.WithDeletion(deletion)
	if err != nil {
		return nil, fmt.Errorf("enable account deletion: %w", err)
	}
	svc, err = svc.WithProfiles(func(_ context.Context, viewer accounts.Account, id uuid.UUID) bool {
		return viewer.ID == id
	})
	if err != nil {
		return nil, fmt.Errorf("enable account profiles: %w", err)
	}
	if opts.OIDC != nil && opts.OIDC.realm() {
		issuer := opts.OIDC.Issuer
		mapped, mapErr := svc.WithProviderAccountURLs(map[string]string{issuer: strings.TrimRight(issuer, "/") + "/account"})
		if mapErr == nil {
			svc = mapped
		}
	}
	h, err := svc.Handler(origin, opts.Cookies.SessionName(), opts.Cookies.CSRFName())
	if err != nil {
		return nil, fmt.Errorf("build account handler: %w", err)
	}
	if opts.OIDC != nil {
		base := opts.APIURL
		if base == "" {
			base = origin + "/api"
		}
		if opts.OIDC.AppOrigin != origin || opts.OIDC.RedirectURL != base+providerCallback {
			return nil, errors.New("provider callback must use the API base")
		}
		h, err = withProvider(h, opts, box, allow, svc)
		if err != nil {
			return nil, err
		}
	}
	return &BrowserAccounts{
		workers: workers,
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
			if r.URL.Path == "/v1/sessions/logout-others" {
				http.NotFound(w, r)
				return
			}
			h.ServeHTTP(w, r.WithContext(reqctx.With(r.Context(), w, r)))
		}),
		OwnerSessions: OwnerSessions{Cookies: opts.Cookies, Pool: opts.DB, Clock: clock},
		MCPKeys:       MCPKeys{Accounts: svc, Options: opts},
	}, nil
}

func accountAllowance(opts Options) func(context.Context, string) bool {
	confirmations := NewLimiter(3, 15*time.Minute, opts.Now)
	return func(ctx context.Context, key string) bool {
		r := reqctx.Request(ctx)
		if r == nil {
			return false
		}
		ok, _ := opts.Limiter.Allow("accounts:" + ClientKey(r, opts.ClientIPHeader))
		// Only this operation supplies the signed-in account's normalized email
		// after authorization and before accounts-go queues the confirmation.
		if ok && r.Method == http.MethodPost && r.URL.Path == "/v1/accounts/current/email-confirmation" {
			ok, _ = confirmations.Allow(key)
		}
		return ok
	}
}

// CloseMail waits for accepted mail after both HTTP and cleanup have stopped.
func (b *BrowserAccounts) CloseMail(deadline time.Time) {
	b.workers.Close(deadline)
}

// RunCleanup removes expired sessions and handles deferred deletions immediately and on each subsequent tick.
func (b *BrowserAccounts) RunCleanup(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	q := sqlcgen.New(b.Pool)
	for ctx.Err() == nil {
		now := b.Clock.Now()
		if err := b.deleteExpiredSessions(ctx, now); err != nil && ctx.Err() == nil {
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

func (b *BrowserAccounts) deleteExpiredSessions(ctx context.Context, now time.Time) error {
	return pgx.BeginFunc(ctx, b.Pool, func(tx pgx.Tx) error {
		q := shared.New(tx)
		if err := q.PruneSessionAuthorizations(ctx, now); err != nil {
			return fmt.Errorf("prune authorizations: %w", err)
		}
		if err := q.PruneSessionThrottles(ctx, now); err != nil {
			return fmt.Errorf("prune session throttles: %w", err)
		}
		if err := q.PruneSessionChallenges(ctx, now); err != nil {
			return fmt.Errorf("prune challenges: %w", err)
		}
		if err := q.PruneSessionEnrollments(ctx, now); err != nil {
			return fmt.Errorf("prune enrollments: %w", err)
		}
		return q.DeleteExpiredSessions(ctx, now)
	})
}
