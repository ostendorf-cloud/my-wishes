// SPDX-License-Identifier: Apache-2.0

package db_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/ostendorf-cloud/accounts-go"

	"github.com/ostendorf-cloud/my-wishes/internal/auth"
	"github.com/ostendorf-cloud/my-wishes/internal/db"
	"github.com/ostendorf-cloud/my-wishes/internal/db/dbtest"
	"github.com/ostendorf-cloud/my-wishes/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/my-wishes/internal/token"
)

func TestFreshCutover(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	url := dbtest.New(t)
	pool := sessionPool(t, url)
	results := make(chan error, 2)
	for range 2 {
		go func() { results <- db.Cutover(ctx, url, slog.New(slog.DiscardHandler), nil) }()
	}
	for range 2 {
		if err := <-results; err != nil {
			t.Error(err)
		}
	}
	if err := db.RequireAccounts(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "ALTER TABLE accounts DISABLE TRIGGER project_owner"); err != nil {
		t.Fatal(err)
	}
	if err := db.Cutover(ctx, url, slog.New(slog.DiscardHandler), nil); err == nil || !strings.Contains(err.Error(), "missing owner projection") {
		t.Fatalf("disabled trigger: %v", err)
	}
}

func TestCutoverRejectsUnexpectedSessionColumn(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	url := dbtest.New(t)
	logger := slog.New(slog.DiscardHandler)
	if err := db.Cutover(ctx, url, logger, nil); err != nil {
		t.Fatal(err)
	}
	pool := sessionPool(t, url)
	if _, err := pool.Exec(ctx, "ALTER TABLE sessions RENAME COLUMN last_used_at TO unexpected"); err != nil {
		t.Fatal(err)
	}
	if err := db.Cutover(ctx, url, logger, nil); err == nil || !strings.Contains(err.Error(), "unexpected accounts session table") {
		t.Fatalf("unexpected session column: %v", err)
	}
}

func TestPopulatedCutover(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	url := dbtest.NewMigrated(t)
	pool := sessionPool(t, url)
	logger := slog.New(slog.DiscardHandler)
	if err := db.RequireAccounts(ctx, pool); err == nil || !strings.Contains(err.Error(), "incomplete") {
		t.Fatalf("before import: %v", err)
	}
	q := sqlcgen.New(pool)
	owner, now := sessionOwner(t, q)
	live := sessionParams(owner.ID, 2, now)
	session, err := token.Random(32)
	if err != nil {
		t.Fatal(err)
	}
	csrf, err := token.Random(32)
	if err != nil {
		t.Fatal(err)
	}
	live.TokenHash = token.Hash(session)
	live.CsrfHash = token.Hash(csrf)
	bearer, err := auth.NewAPIToken()
	if err != nil {
		t.Fatal(err)
	}
	recovery, err := auth.GenerateRecoveryCodes(1)
	if err != nil {
		t.Fatal(err)
	}
	recoveryHash := auth.HashRecoveryCode(recovery[0])
	if err := q.CreateSession(ctx, live); err != nil {
		t.Fatal(err)
	}
	box, err := auth.NewSecretBox(bytes.Repeat([]byte{1}, 32))
	if err != nil {
		t.Fatal(err)
	}
	sealed, err := box.Seal(owner.ID, make([]byte, 20))
	if err != nil {
		t.Fatal(err)
	}
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	const password = "example synthetic passphrase"
	hash, err := auth.HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	exec("UPDATE owners SET password_hash=$1", hash)
	exec("INSERT INTO owner_totp(id,owner_id,secret_ciphertext,confirmed_at,created_at,updated_at) VALUES($1,$1,$2,$3,$3,$3)", owner.ID, sealed, now)
	exec("INSERT INTO owner_recovery_codes(id,owner_id,code_hash,created_at,updated_at) VALUES($1,$1,$2,$3,$3)", owner.ID, recoveryHash, now)
	exec("INSERT INTO owner_identities(id,owner_id,issuer,subject,created_at,updated_at) VALUES($1,$1,'https://example.org','subject',$2,$2)", owner.ID, now)
	exec("INSERT INTO api_tokens(id,owner_id,name,scope,token_hash,created_at,updated_at) VALUES($1,$1,'demo','read',$2,$3,$3)", owner.ID, token.Hash(bearer), now)
	exec("INSERT INTO mcp_refusals(id,owner_id,token_id,token_name,tool,reason,created_at,updated_at) VALUES($1,$1,$1,'demo','write','scope',$2,$2)", owner.ID, now)
	original := legacyRows(t, pool)
	pool.Close()
	backup := dbtest.Snapshot(t, url)
	if err := db.Cutover(ctx, url, logger, box); err != nil {
		t.Fatal(err)
	}
	// Restore to a separate database before any application writes.
	url = dbtest.Snapshot(t, backup)
	pool = sessionPool(t, url)
	if legacyRows(t, pool) != original {
		t.Fatal("restored compatibility view changed session data")
	}
	exec("CREATE OR REPLACE VIEW sessions AS SELECT id,token_hash,csrf_hash,owner_id,created_at,updated_at,expires_at FROM owner_sessions WHERE false")
	if err := db.Cutover(ctx, url, logger, box); err == nil || !strings.Contains(err.Error(), "expected the owner session") {
		t.Fatalf("altered view: %v", err)
	}
	exec("DROP VIEW sessions")
	wrong, err := auth.NewSecretBox(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Cutover(ctx, url, logger, wrong); err == nil || !strings.Contains(err.Error(), "cannot open") {
		t.Fatalf("wrong key: %v", err)
	}
	exec("ALTER TABLE account_imports ADD CONSTRAINT force_abort CHECK(false)")
	if err := db.Cutover(ctx, url, logger, box); err == nil || !strings.Contains(err.Error(), "force_abort") {
		t.Fatalf("failed import: %v", err)
	}
	check := func(query string, args ...any) {
		t.Helper()
		var ok bool
		if err := pool.QueryRow(ctx, query, args...).Scan(&ok); err != nil || !ok {
			t.Fatalf("%s: %v", query, err)
		}
	}
	check("SELECT NOT EXISTS(SELECT 1 FROM accounts) AND NOT EXISTS(SELECT 1 FROM api_keys)")
	exec("ALTER TABLE account_imports DROP CONSTRAINT force_abort")
	if err := db.Cutover(ctx, url, logger, box); err != nil {
		t.Fatal(err)
	}
	if err := db.Cutover(ctx, url, logger, wrong); err == nil || !strings.Contains(err.Error(), "cannot open") {
		t.Fatalf("wrong key on completed import: %v", err)
	}
	// Undo profile_copy and profile_seed before writing the legacy profile.
	for range 2 {
		if err := accounts.Rollback(ctx, pool); err != nil {
			t.Fatal(err)
		}
	}
	check("SELECT NOT EXISTS(SELECT FROM accounts_go_version WHERE version_id=20261229174612 AND is_applied) AND NOT EXISTS(SELECT FROM information_schema.columns WHERE table_schema='public' AND table_name='account_profiles' AND column_name='first_name')")
	exec("INSERT INTO account_profiles(id,account_id,display_name,picture,picture_version,created_at,updated_at) VALUES($1,$1,'Legacy',decode('abcd','hex'),$1,$2,$2)", owner.ID, now)
	if err := db.Cutover(ctx, url, logger, box); err != nil {
		t.Fatal(err)
	}
	check("SELECT EXISTS(SELECT FROM accounts_go_version WHERE version_id=20261229174612 AND is_applied)")
	check("SELECT a.email=$2 AND i.issuer='https://example.org' AND i.subject='subject' FROM accounts a JOIN oidc_identities i ON i.account_id=a.id WHERE a.id=$1", owner.ID, owner.Email)
	check("SELECT display_name='Legacy' AND first_name IS NULL AND last_name IS NULL AND picture_version=$1 AND picture=decode('abcd','hex') FROM account_profiles WHERE account_id=$1", owner.ID)
	exec("UPDATE totp_enrollments SET key_version='unknown'")
	if err := db.Cutover(ctx, url, logger, box); err == nil || !strings.Contains(err.Error(), "key version") {
		t.Fatalf("unknown key version: %v", err)
	}
	exec("UPDATE totp_enrollments SET key_version='initial'")
	check("SELECT token_hash=$1 AND csrf_hash=$2 AND revoked_at IS NULL FROM sessions", live.TokenHash, live.CsrfHash)
	check("SELECT secret_ciphertext=$1 AND session_id IS NULL FROM totp_enrollments", sealed)
	check("SELECT code_hash=$1 AND used_at IS NULL FROM totp_recovery_codes", recoveryHash)
	check("SELECT token_id=k.id FROM mcp_refusals CROSS JOIN api_keys k")
	svc, err := auth.NewAccounts(auth.Options{DB: pool, Cookies: auth.Cookies{SessionTTL: time.Hour}, TOTPKey: bytes.Repeat([]byte{1}, 32)}, importClock{now}, func(context.Context, string) bool { return true })
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Signup(ctx, "closed@example.org", password); !errors.Is(err, accounts.ErrForbidden) {
		t.Fatalf("closed signup: %v", err)
	}
	testProviderPolicy(t, accounts.NewPostgres(pool), svc, live.ID, now)
	check("SELECT password_hash IS NULL FROM owners WHERE id=$1", live.ID)
	check("SELECT password_hash IS NULL FROM accounts WHERE id=$1", live.ID)
	mcp := auth.MCPKeys{Accounts: svc, Options: auth.Options{DB: pool, Logger: logger}}
	req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/api/mcp", nil)
	req.Header.Set("Authorization", "Bearer "+bearer)
	principal, key, err := mcp.AuthenticateToken(ctx, req)
	if err != nil || principal.OwnerID != owner.ID || key.ID != owner.ID || key.Name != "demo" || key.Scope != auth.ScopeRead || key.CanWrite() {
		t.Fatalf("imported read key: %v", err)
	}
	if a, err := svc.Current(ctx, session); err != nil || a.ID != owner.ID {
		t.Fatalf("imported session: %v", err)
	}
	sessions := auth.OwnerSessions{Pool: pool, Clock: importClock{now}}
	write := httptest.NewRequestWithContext(ctx, http.MethodPost, "/api/lists", nil)
	write.Header.Set("Authorization", "Bearer "+bearer)
	write.Header.Add("Cookie", sessions.GuestName()+"="+session)
	if _, err := sessions.Authenticate(ctx, write); err == nil {
		t.Fatal("owner route accepted guest or MCP credentials")
	}
	write.Header.Add("Cookie", sessions.SessionName()+"="+session)
	current, err := sessions.Authenticate(ctx, write)
	if err != nil || current.OwnerID != owner.ID || !current.HasPassword || !current.TOTPEnabled {
		t.Fatalf("imported owner cookie: %v", err)
	}
	write.Header.Set(auth.CSRFHeader, csrf)
	if sessions.CheckCSRF(write, current) == nil {
		t.Fatal("accepted header without cookie")
	}
	write.Header.Add("Cookie", sessions.CSRFName()+"="+csrf)
	if err := sessions.CheckCSRF(write, current); err != nil {
		t.Fatalf("imported CSRF: %v", err)
	}
	if err := svc.Logout(ctx, session, csrf); err != nil {
		t.Fatal(err)
	}
	if _, err := sessions.Authenticate(ctx, write); err == nil {
		t.Fatal("owner route accepted revoked session")
	}
	challenge := func() string {
		t.Helper()
		_, err := svc.Login(ctx, owner.Email, password)
		var required *accounts.ChallengeRequired
		if !errors.As(err, &required) {
			t.Fatalf("expected factor challenge: %v", err)
		}
		return required.Challenge
	}
	if grant, err := svc.CompleteLogin(ctx, challenge(), accounts.Proof{TOTPCode: auth.CodeAt(make([]byte, 20), auth.Step(now))}); err != nil || grant.Account.ID != owner.ID {
		t.Fatalf("imported TOTP: %v", err)
	}
	if grant, err := svc.CompleteLogin(ctx, challenge(), accounts.Proof{RecoveryCode: recovery[0]}); err != nil || grant.Account.ID != owner.ID {
		t.Fatalf("imported recovery code: %v", err)
	}
	check("SELECT used_at IS NOT NULL FROM totp_recovery_codes")
	_ = challenge()
	exec("ALTER TABLE api_keys ADD CONSTRAINT force_abort CHECK (revoked_at IS NULL) NOT VALID")
	if r, err := auth.ResetAccountPassword(ctx, pool, owner.Email, true, now); err == nil || r.Password != "" {
		t.Fatal("failed reset returned a password or succeeded")
	}
	check("SELECT password_hash=$2 FROM accounts WHERE id=$1", owner.ID, hash)
	check("SELECT EXISTS(SELECT 1 FROM sessions WHERE account_id=$1 AND revoked_at IS NULL)", owner.ID)
	check("SELECT EXISTS(SELECT 1 FROM totp_challenges WHERE consumed_at IS NULL)")
	check("SELECT EXISTS(SELECT 1 FROM totp_recovery_codes)")
	exec("ALTER TABLE api_keys DROP CONSTRAINT force_abort")
	kept, err := auth.ResetAccountPassword(ctx, pool, owner.Email, false, now)
	if err != nil || !kept.SecondFactorOn || !kept.HadPassword {
		t.Fatalf("preserve factor: %v", err)
	}
	if _, _, err := mcp.AuthenticateToken(ctx, req); err == nil {
		t.Fatal("MCP accepted revoked key still present in legacy storage")
	}
	check("SELECT NOT EXISTS(SELECT 1 FROM totp_challenges)")
	check("SELECT NOT EXISTS(SELECT 1 FROM sessions WHERE account_id=$1 AND revoked_at IS NULL)", owner.ID)
	check("SELECT NOT EXISTS(SELECT 1 FROM api_keys WHERE account_id=$1 AND revoked_at IS NULL)", owner.ID)
	check("SELECT used_at IS NOT NULL FROM totp_recovery_codes")
	removed, err := auth.ResetAccountPassword(ctx, pool, owner.Email, true, now)
	if err != nil || !removed.SecondFactorRemoved {
		t.Fatalf("remove factor: %v", err)
	}
	check("SELECT NOT EXISTS(SELECT 1 FROM totp_recovery_codes)")
	grant, err := svc.Login(ctx, owner.Email, removed.Password)
	if err != nil || grant.Account.ID != owner.ID {
		t.Fatalf("new password: %v", err)
	}
	first, err := auth.ResetAccountPassword(ctx, pool, " NEW@example.org ", false, now)
	if err != nil || first.HadPassword || first.Password == "" {
		t.Fatalf("first operator password: %v", err)
	}
	check("SELECT EXISTS(SELECT 1 FROM oidc_identities WHERE account_id=$1)", live.ID)
	check("SELECT password_hash IS NULL FROM owners WHERE id=$1", live.ID)
	// Simulate completed cleanup of the newly projected owner.
	exec("DELETE FROM owners WHERE id=$1", live.ID)
	exec("DELETE FROM oidc_identities WHERE account_id=$1", live.ID)
	exec("DELETE FROM api_keys WHERE account_id=$1", live.ID)
	exec("DELETE FROM credential_authorizations WHERE account_id=$1", live.ID)
	exec("DELETE FROM sessions WHERE account_id=$1", live.ID)
	exec("DELETE FROM accounts WHERE id=$1", live.ID)
	exec("UPDATE api_keys SET revoked_at=now(); UPDATE sessions SET revoked_at=now() WHERE revoked_at IS NULL")
	// Operator removal retires the factor. The legacy ciphertext must no longer gate startup.
	if err := db.Cutover(ctx, url, logger, wrong); err != nil {
		t.Fatal(err)
	}
	check("SELECT NOT EXISTS(SELECT 1 FROM accounts WHERE id=$1) AND NOT EXISTS(SELECT 1 FROM owners WHERE id=$1)", live.ID)
	check("SELECT revoked_at IS NOT NULL AND NOT EXISTS(SELECT 1 FROM sessions WHERE revoked_at IS NULL) FROM api_keys")
	exec("DELETE FROM api_keys")
	check("SELECT token_id IS NULL AND token_name='demo' FROM mcp_refusals")
}

type importClock struct{ now time.Time }

func (c importClock) Now() time.Time { return c.now }

func testProviderPolicy(t *testing.T, backend accounts.Store, svc *accounts.Service, id uuid.UUID, now time.Time) {
	t.Helper()
	ctx := t.Context()
	session, err := token.Random(32)
	if err != nil {
		t.Fatal(err)
	}
	csrf, err := token.Random(32)
	if err != nil {
		t.Fatal(err)
	}
	const email = "new@example.org"
	store, ok := backend.(accounts.OIDCStore)
	if !ok {
		t.Fatal("missing OIDC store")
	}
	err = store.CreateIdentity(ctx, accounts.Credential{Account: accounts.Account{ID: id, Email: email}, EmailKey: email}, accounts.Identity{Issuer: "https://example.org", Subject: "provider-only"}, email, accounts.Session{ID: sessionParams(id, 3, now).ID, TokenHash: sha256.Sum256([]byte(session)), CSRFHash: sha256.Sum256([]byte(csrf)), CreatedAt: now, ExpiresAt: now.Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	proof := accounts.CredentialProof{}
	if err := svc.ChangePassword(ctx, session, csrf, "synthetic password", proof); !errors.Is(err, accounts.ErrForbidden) {
		t.Fatalf("first password: %v", err)
	}
	expiry := now.Add(time.Hour)
	if _, err := svc.CreateAPIKey(ctx, session, csrf, "demo", "read", &expiry, proof); !errors.Is(err, accounts.ErrForbidden) {
		t.Fatalf("expiry: %v", err)
	}
	if _, err := svc.CreateAPIKey(ctx, session, csrf, "demo", "admin", nil, proof); !errors.Is(err, accounts.ErrForbidden) {
		t.Fatalf("scope: %v", err)
	}
	if _, err := svc.CreateAPIKey(ctx, session, csrf, "demo", "write", nil, proof); err != nil {
		t.Fatalf("fresh provider session: %v", err)
	}
}

func TestCutoverRejectsUnrepresentableIdentity(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	pool, migrations := sessionMigrations(t)
	if _, err := migrations.UpTo(ctx, 20261228040817); err != nil {
		t.Fatal(err)
	}
	url := pool.Config().ConnString()
	owner, now := sessionOwner(t, sqlcgen.New(pool))
	// The old schema accepts a nonempty subject consisting entirely of spaces.
	_, err := pool.Exec(ctx, `INSERT INTO owner_identities
		(id, owner_id, issuer, subject, created_at, updated_at)
		VALUES ($1,$1,'https://example.org',' ',$2,$2)`, owner.ID, now)
	if err != nil {
		t.Fatal(err)
	}
	err = db.Cutover(ctx, url, slog.New(slog.DiscardHandler), nil)
	if err == nil || !strings.Contains(err.Error(), "1 blank provider subject") {
		t.Fatalf("unexpected identity import result: %v", err)
	}
	var intact bool
	err = pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM owner_identities WHERE owner_id=$1 AND subject=' ')
		AND to_regclass('public.accounts') IS NULL
		AND (SELECT relkind FROM pg_class WHERE oid='public.sessions'::regclass)='v'
		AND to_regclass('public.account_imports') IS NULL
		AND NOT EXISTS (SELECT 1 FROM goose_db_version WHERE version_id > 20261228040817)`, owner.ID).Scan(&intact)
	if err != nil || !intact {
		t.Fatalf("legacy identity or import state changed: %v", err)
	}
}

func TestCutoverResumesPartialLibraryHistory(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	url := dbtest.NewMigrated(t)
	pool := sessionPool(t, url)
	logger := slog.New(slog.DiscardHandler)
	// Interrupt the second library migration after the sessions table commits.
	if _, err := pool.Exec(ctx, "CREATE TABLE totp_challenges (id uuid PRIMARY KEY)"); err != nil {
		t.Fatal(err)
	}
	if err := db.Cutover(ctx, url, logger, nil); err == nil || !strings.Contains(err.Error(), "TOTP tables already exist") {
		t.Fatalf("interrupted migration: %v", err)
	}
	var partial bool
	err := pool.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM accounts_go_version WHERE is_applied AND version_id > 0) = 1
		AND EXISTS (SELECT 1 FROM accounts_go_version WHERE version_id = 20261227083824)
		AND NOT EXISTS (SELECT 1 FROM goose_db_version WHERE version_id = 20261227083824)
		AND NOT EXISTS (SELECT 1 FROM account_imports)`).Scan(&partial)
	if err != nil || !partial {
		t.Fatalf("partial history = %v, error %v", partial, err)
	}
	if err := db.RequireAccounts(ctx, pool); err == nil {
		t.Fatal("allowed startup during the import")
	}
	if _, err := pool.Exec(ctx, "DROP TABLE totp_challenges"); err != nil {
		t.Fatal(err)
	}
	if err := db.Cutover(ctx, url, logger, nil); err != nil {
		t.Fatal(err)
	}
	if err := db.RequireAccounts(ctx, pool); err != nil {
		t.Fatal(err)
	}
}

func TestConcurrentProfileCreation(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	url := dbtest.New(t)
	if err := db.Cutover(ctx, url, slog.New(slog.DiscardHandler), nil); err != nil {
		t.Fatal(err)
	}
	pool := sessionPool(t, url)
	store := accounts.NewPostgres(pool).(accounts.SeedIdentityStore)
	identity := accounts.Identity{Issuer: "https://example.org", Subject: "shared"}
	type result struct {
		name string
		err  error
	}
	results := make(chan result, 2)
	start := make(chan struct{})
	for _, name := range []string{"first", "second"} {
		email := name + "@example.org"
		c := accounts.Credential{Account: accounts.Account{ID: uuid.New(), Email: email}, EmailKey: email}
		now := time.Now().UTC()
		grant := accounts.Session{ID: uuid.New(), CreatedAt: now, ExpiresAt: now.Add(time.Hour), TokenHash: sha256.Sum256([]byte(name)), CSRFHash: sha256.Sum256([]byte(email))}
		profile := accounts.PrepareProfileSeed(accounts.ProfileSeed{GivenName: &name}, "", nil)
		go func() {
			<-start
			results <- result{name, store.CreateIdentityWithSeed(ctx, c, identity, email, grant, profile, nil)}
		}()
	}
	close(start)
	winner, loser := <-results, <-results
	if winner.err != nil {
		winner, loser = loser, winner
	}
	if winner.err != nil || !errors.Is(loser.err, accounts.ErrUnauthorized) {
		t.Fatalf("creation results %v, %v", winner.err, loser.err)
	}
	var intact bool
	err := pool.QueryRow(ctx, "SELECT (SELECT count(*) FROM accounts)=1 AND (SELECT count(*) FROM sessions)=1 AND (SELECT first_name FROM account_profiles)=$1", winner.name).Scan(&intact)
	if err != nil || !intact {
		t.Fatalf("lost winning profile: %v", err)
	}
}
