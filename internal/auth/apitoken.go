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
	"github.com/ostendorf-cloud/accounts-go"

	"github.com/ostendorf-cloud/my-wishes/internal/db"
	"github.com/ostendorf-cloud/my-wishes/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/my-wishes/internal/db/sqlcgen/shared"
	"github.com/ostendorf-cloud/my-wishes/internal/problem"
	"github.com/ostendorf-cloud/my-wishes/internal/token"
)

const (
	// TokenPrefix starts every API token, so a leaked one is easy to recognize and to scan for.
	TokenPrefix = "wl_"
	// TokenBytes is the number of random bytes of an API token.
	TokenBytes = 32

	// ScopeRead lets a token read the lists and wishes of its owner.
	ScopeRead = "read"
	// ScopeWrite lets a token also create and change them.
	ScopeWrite = "write"
	// ScopeFull grants owner REST access.
	ScopeFull = "full"

	// touchInterval is how often last_used_at of a token is written at most.
	touchInterval = time.Minute
	// refusalRetention is how long a refused call stays in the audit.
	refusalRetention = 90 * 24 * time.Hour

	bearerScheme = "Bearer"
)

// TokenInfo is the API token of a request.
type TokenInfo struct {
	ID    uuid.UUID
	Name  string
	Scope string
}

// CanWrite reports whether the token may change lists and wishes.
func (t TokenInfo) CanWrite() bool { return t.Scope == ScopeWrite }

// NewAPIToken makes the secret of a token: the prefix and random bytes. The database keeps only its hash.
func NewAPIToken() (string, error) {
	r, err := token.Random(TokenBytes)
	if err != nil {
		return "", fmt.Errorf("make api token: %w", err)
	}
	return TokenPrefix + r, nil
}

// ParseBearer returns the token of an Authorization header. It accepts only the scheme Bearer, one
// space and a token of the form NewAPIToken makes, so a malformed value never reaches the database.
func ParseBearer(header string) (string, bool) {
	scheme, value, ok := strings.Cut(header, " ")
	if !ok || !strings.EqualFold(scheme, bearerScheme) {
		return "", false
	}
	rest, ok := strings.CutPrefix(value, TokenPrefix)
	if !ok || !token.Valid(rest, TokenBytes) {
		return "", false
	}
	return value, true
}

// errBearer is the answer for a missing, malformed, unknown or revoked token. It names the scheme, so a
// client knows what to send, and never says which of the four it was.
func errBearer() *problem.Error {
	e := *problem.ErrUnauthenticated
	e.Title = "A valid API token is required"
	e.Header = http.Header{"Www-Authenticate": {bearerScheme}}
	return &e
}

// AuthenticateToken finds the owner and the token of a request with a bearer token. A missing,
// malformed, unknown or revoked token answers unauthenticated with the header WWW-Authenticate. Those
// failures have no owner to show them to: they go to the log and to a counter, and past the limit of
// a client they answer rate_limited. The cookie of a session does not open this door.
func (s *Service) AuthenticateToken(ctx context.Context, r *http.Request) (Session, TokenInfo, error) {
	return authenticateBearer(ctx, r, s.opts, s.legacyToken)
}

// MCPKeys authenticates MCP requests against shared accounts.
type MCPKeys struct {
	Accounts *accounts.Service
	Options  Options
}

// AuthenticateToken admits read keys too. The tool records refused write attempts.
func (m MCPKeys) AuthenticateToken(ctx context.Context, r *http.Request) (Session, TokenInfo, error) {
	return authenticateBearer(ctx, r, m.Options, m.lookup)
}

func (m MCPKeys) lookup(ctx context.Context, secret string) (Session, TokenInfo, error) {
	p, err := m.Accounts.VerifyAPIKey(ctx, secret, "mcp", ScopeRead)
	if err != nil {
		return Session{}, TokenInfo{}, err
	}
	name, err := shared.New(m.Options.DB).ActiveKeyName(ctx, shared.ActiveKeyNameParams{KeyID: p.KeyID, Owner: p.Account.ID})
	if db.IsNoRows(err) {
		return Session{}, TokenInfo{}, accounts.ErrUnauthorized
	}
	if err != nil {
		return Session{}, TokenInfo{}, fmt.Errorf("read API key name: %w", err)
	}
	return Session{OwnerID: p.Account.ID, Email: p.Account.Email}, TokenInfo{ID: p.KeyID, Name: name, Scope: p.Scope}, nil
}

type bearerLookup func(context.Context, string) (Session, TokenInfo, error)

func authenticateBearer(ctx context.Context, r *http.Request, opts Options, lookup bearerLookup) (Session, TokenInfo, error) {
	key := "mcp:" + ClientKey(r, opts.ClientIPHeader)
	if opts.Limiter != nil {
		if over, wait := opts.Limiter.Over(key); over {
			return Session{}, TokenInfo{}, problem.RateLimited(wait)
		}
	}
	fail := func(reason string) (Session, TokenInfo, error) {
		if opts.TokenFailures != nil {
			opts.TokenFailures.Inc()
		}
		opts.Logger.WarnContext(ctx, "api token refused", "reason", reason)
		if opts.Limiter != nil {
			if ok, wait := opts.Limiter.Allow(key); !ok {
				return Session{}, TokenInfo{}, problem.RateLimited(wait)
			}
		}
		return Session{}, TokenInfo{}, errBearer()
	}

	if len(r.Header.Values("Authorization")) > 1 {
		return fail("malformed")
	}
	header := r.Header.Get("Authorization")
	if header == "" {
		return fail("missing")
	}
	secret, ok := ParseBearer(header)
	if !ok {
		return fail("malformed")
	}

	session, info, err := lookup(ctx, secret)
	if errors.Is(err, accounts.ErrUnauthorized) {
		return fail("unknown or revoked")
	}
	if err != nil {
		return Session{}, TokenInfo{}, problem.ErrInternal.WithCause(err)
	}
	return session, info, nil
}

func (s *Service) legacyToken(ctx context.Context, secret string) (Session, TokenInfo, error) {
	row, err := s.q.GetActiveTokenByHash(ctx, token.Hash(secret))
	if db.IsNoRows(err) {
		return Session{}, TokenInfo{}, accounts.ErrUnauthorized
	}
	if err != nil {
		return Session{}, TokenInfo{}, fmt.Errorf("get api token: %w", err)
	}
	now := s.opts.Now()
	if row.LastUsedAt == nil || now.Sub(*row.LastUsedAt) >= touchInterval {
		older := now.Add(-touchInterval)
		err := s.q.TouchApiToken(ctx, sqlcgen.TouchApiTokenParams{ID: row.TokenID, Now: &now, OlderThan: &older})
		if err != nil {
			return Session{}, TokenInfo{}, fmt.Errorf("touch api token: %w", err)
		}
	}
	return Session{OwnerID: row.OwnerID, Email: row.Email},
		TokenInfo{ID: row.TokenID, Name: row.Name, Scope: row.Scope},
		nil
}

// AuthenticateREST verifies a full key without consulting browser cookies.
func (b *BrowserAccounts) AuthenticateREST(ctx context.Context, r *http.Request) (Session, error) {
	session, _, err := authenticateBearer(ctx, r, b.Options, b.restOwner)
	return session, err
}

func (b *BrowserAccounts) restOwner(ctx context.Context, secret string) (Session, TokenInfo, error) {
	p, err := b.Accounts.VerifyAPIKey(ctx, secret, "rest", ScopeFull)
	if err != nil {
		return Session{}, TokenInfo{}, err
	}
	q := shared.New(b.Options.DB)
	password, err := q.KeyOwnerHasPassword(ctx, p.Account.ID)
	if err != nil {
		return Session{}, TokenInfo{}, fmt.Errorf("read password state: %w", err)
	}
	factor, err := q.HasConfirmedFactor(ctx, p.Account.ID)
	if err != nil {
		return Session{}, TokenInfo{}, fmt.Errorf("read factor state: %w", err)
	}
	return Session{OwnerID: p.Account.ID, Email: p.Account.Email, HasPassword: password, TOTPEnabled: factor}, TokenInfo{}, nil
}
