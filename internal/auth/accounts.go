// SPDX-License-Identifier: Apache-2.0

package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ostendorf-cloud/accounts-go"
)

type accountBackend interface {
	accounts.TOTPStore
	accounts.APIKeyStore
	accounts.OIDCReturnStore
	accounts.DeletionStore
}

type ownerStore struct{ accountBackend }

// ReplacePassword keeps the first password on a provider account operator-only.
// PostgreSQL rechecks the supplied snapshot under the account lock.
func (s ownerStore) ReplacePassword(ctx context.Context, c accounts.Credential, session [32]byte, hash string, clock accounts.Clock, proof accounts.Authorization) error {
	if c.PasswordHash == nil {
		return accounts.ErrForbidden
	}
	return s.accountBackend.ReplacePassword(ctx, c, session, hash, clock, proof)
}

// NewAccounts applies the owner password and MCP policies to the shared service.
func NewAccounts(pool *pgxpool.Pool, clock accounts.Clock, lifetime time.Duration, key []byte, signup bool, allow func(context.Context, string) bool) (*accounts.Service, error) {
	backend, ok := accounts.NewPostgres(pool).(accountBackend)
	if !ok {
		return nil, fmt.Errorf("incomplete account storage")
	}
	svc, err := accounts.NewWithTOTP(accounts.Config{
		Store: ownerStore{backend}, Clock: clock, Lifetime: lifetime, Allow: allow,
		Admit: func(context.Context, accounts.Account) bool { return true },
	}, accounts.TOTPConfig{Issuer: "My Wishes", CurrentVersion: "initial", Key: func(version string) []byte {
		if version != "initial" {
			return nil
		}
		return key
	}})
	if err != nil {
		return nil, fmt.Errorf("configure owner factors: %w", err)
	}
	svc, err = svc.WithSignInPolicy(accounts.SignInPolicy{DisableSignup: !signup})
	if err != nil {
		return nil, fmt.Errorf("configure password signup: %w", err)
	}
	return svc.WithAPIKeys(accounts.APIKeyConfig{
		Prefix: TokenPrefix, Limit: 20,
		Create: func(_ context.Context, _ accounts.Account, scope string, expiry *time.Time) bool {
			return expiry == nil && (scope == ScopeRead || scope == ScopeWrite)
		},
		// Authenticate at read level first. The tool records refused writes.
		Use: func(_ context.Context, _ accounts.Account, k accounts.APIKey, channel, permission string) bool {
			return channel == "mcp" && k.ExpiresAt == nil && permission == ScopeRead && (k.Scope == ScopeRead || k.Scope == ScopeWrite)
		},
	})
}
