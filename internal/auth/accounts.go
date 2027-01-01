// SPDX-License-Identifier: Apache-2.0

package auth

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ostendorf-cloud/accounts-go"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/ostendorf-cloud/my-wishes/internal/db/sqlcgen/shared"
	"github.com/ostendorf-cloud/my-wishes/internal/problem"
	"github.com/ostendorf-cloud/my-wishes/internal/token"
)

type accountBackend interface {
	accounts.TOTPStore
	accounts.APIKeyStore
	accounts.OIDCReturnStore
	accounts.DeletionStore
	accounts.ProfileStore
	accounts.ProfileUpdateStore
	accounts.SeedIdentityStore
	accounts.SessionManagementStore
	accounts.ProfileIdentityStore
	accounts.MailStore
}

type ownerStore struct {
	accountBackend
	created     prometheus.Counter
	keysCreated prometheus.Counter
}

func (s ownerStore) SaveAPIKey(ctx context.Context, c accounts.Credential, session [32]byte, clock accounts.Clock, key accounts.APIKey, digest [32]byte, limit int, proof accounts.Authorization) error {
	err := s.accountBackend.SaveAPIKey(ctx, c, session, clock, key, digest, limit, proof)
	if err == nil && s.keysCreated != nil {
		s.keysCreated.Inc()
	}
	return err
}

func (s ownerStore) Create(ctx context.Context, c accounts.Credential, session accounts.Session) error {
	err := s.accountBackend.Create(ctx, c, session)
	if err == nil && s.created != nil {
		s.created.Inc()
	}
	return err
}

func (s ownerStore) CreateIdentityWithSeed(ctx context.Context, c accounts.Credential, identity accounts.Identity, email string, session accounts.Session, profile accounts.PreparedProfile, created func(context.Context, pgx.Tx, accounts.Account) error) error {
	err := s.accountBackend.CreateIdentityWithSeed(ctx, c, identity, email, session, profile, created)
	if err == nil && s.created != nil {
		s.created.Inc()
	}
	return err
}

// ReplacePassword keeps the first password on a provider account operator-only.
// PostgreSQL rechecks the supplied snapshot under the account lock.
func (s ownerStore) ReplacePassword(ctx context.Context, c accounts.Credential, session [32]byte, hash string, clock accounts.Clock, proof accounts.Authorization) error {
	if c.PasswordHash == nil {
		return accounts.ErrForbidden
	}
	return s.accountBackend.ReplacePassword(ctx, c, session, hash, clock, proof)
}

// NewAccounts applies the owner password and MCP policies to the shared service.
func NewAccounts(opts Options, clock accounts.Clock, allow func(context.Context, string) bool) (*accounts.Service, error) {
	backend, ok := accounts.NewPostgres(opts.DB).(accountBackend)
	if !ok {
		return nil, fmt.Errorf("incomplete account storage")
	}
	svc, err := accounts.NewWithTOTP(accounts.Config{
		Store: ownerStore{
			accountBackend: backend,
			created:        opts.AccountsCreated,
			keysCreated:    opts.APIKeysCreated,
		},
		Clock: clock, Lifetime: opts.Cookies.SessionTTL, Allow: allow,
		Admit: func(context.Context, accounts.Account) bool { return true },
	}, accounts.TOTPConfig{Issuer: "My Wishes", CurrentVersion: "initial", Key: func(version string) []byte {
		if version != "initial" {
			return nil
		}
		return opts.TOTPKey
	}})
	if err != nil {
		return nil, fmt.Errorf("configure owner factors: %w", err)
	}
	svc, err = svc.WithSignInPolicy(accounts.SignInPolicy{DisableSignup: !opts.SignupEnabled})
	if err != nil {
		return nil, fmt.Errorf("configure password signup: %w", err)
	}
	return svc.WithAPIKeys(accounts.APIKeyConfig{
		Prefix: TokenPrefix, Limit: 20,
		Create: func(_ context.Context, _ accounts.Account, scope string, expiry *time.Time) bool {
			return expiry == nil && (scope == ScopeRead || scope == ScopeWrite || scope == ScopeFull)
		},
		Use: allowKey,
	})
}

// OwnerSessions supplies the owner routes with the same live sessions as accounts-go.
type OwnerSessions struct {
	Cookies
	Pool  *pgxpool.Pool
	Clock accounts.Clock
}

// Authenticate accepts one owner cookie. A bearer key never identifies a browser.
func (s OwnerSessions) Authenticate(ctx context.Context, r *http.Request) (Session, error) {
	cookies := r.CookiesNamed(s.SessionName())
	if len(cookies) != 1 || !token.Valid(cookies[0].Value, tokenBytes) {
		return Session{}, problem.ErrUnauthenticated
	}
	digest := sha256.Sum256([]byte(cookies[0].Value))
	c, csrf, err := accounts.NewPostgres(s.Pool).Active(ctx, digest, s.Clock.Now())
	if errors.Is(err, accounts.ErrUnauthorized) {
		return Session{}, problem.ErrUnauthenticated
	}
	if err != nil {
		return Session{}, problem.ErrInternal.WithCause(fmt.Errorf("read account session: %w", err))
	}
	factor, err := shared.New(s.Pool).HasConfirmedFactor(ctx, c.ID)
	if err != nil {
		return Session{}, problem.ErrInternal.WithCause(fmt.Errorf("read account factor: %w", err))
	}
	return Session{OwnerID: c.ID, Email: c.Email, HasPassword: c.PasswordHash != nil, TOTPEnabled: factor, CSRFHash: csrf[:]}, nil
}

func allowKey(_ context.Context, _ accounts.Account, k accounts.APIKey, channel, permission string) bool {
	if k.ExpiresAt != nil {
		return false
	}
	if channel == "rest" {
		return permission == ScopeFull && k.Scope == ScopeFull
	}
	// Authenticate at read level first. The MCP tool records refused writes.
	return channel == "mcp" && permission == ScopeRead && (k.Scope == ScopeRead || k.Scope == ScopeWrite)
}
