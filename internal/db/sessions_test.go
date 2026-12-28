// SPDX-License-Identifier: Apache-2.0

package db_test

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/ostendorf-cloud/my-wishes/internal/auth"
	"github.com/ostendorf-cloud/my-wishes/internal/db"
	"github.com/ostendorf-cloud/my-wishes/internal/db/dbtest"
	"github.com/ostendorf-cloud/my-wishes/internal/db/sqlcgen"
)

func sessionPool(t *testing.T, url string) *pgxpool.Pool {
	t.Helper()
	pool, err := db.Connect(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// Include object IDs so a copy with the same definitions cannot pass as a rename.
func sessionSchema(t *testing.T, pool *pgxpool.Pool, table string) string {
	t.Helper()
	var schema string
	err := pool.QueryRow(t.Context(), `
 SELECT json_build_array($1::regclass::oid,
   (SELECT json_agg(ROW(attname,atttypid,attnotnull) ORDER BY attnum)
    FROM pg_attribute WHERE attrelid=$1::regclass AND attnum>0 AND NOT attisdropped),
   (SELECT json_agg(ROW(oid,conname,pg_get_constraintdef(oid)) ORDER BY oid)
    FROM pg_constraint WHERE conrelid=$1::regclass),
   (SELECT json_agg(ROW(indexrelid,pg_get_indexdef(indexrelid)) ORDER BY indexrelid)
    FROM pg_index WHERE indrelid=$1::regclass))::text`, table).Scan(&schema)
	if err != nil {
		t.Fatal(err)
	}
	return schema
}

func legacyRows(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	var rows string
	err := pool.QueryRow(t.Context(), `SELECT coalesce(json_agg(s ORDER BY id)::text,'[]') FROM sessions s`).Scan(&rows)
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

func sessionMigrations(t *testing.T) (*pgxpool.Pool, *goose.Provider) {
	t.Helper()
	pool := sessionPool(t, dbtest.New(t))
	conn := stdlib.OpenDBFromPool(pool)
	t.Cleanup(func() { _ = conn.Close() })
	migrations, err := goose.NewProvider(goose.DialectPostgres, conn, os.DirFS("migrations"), goose.WithAllowOutofOrder(true))
	if err != nil {
		t.Fatal(err)
	}
	return pool, migrations
}

func TestSessionRollbackRejectsFilteredView(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	pool, migrations := sessionMigrations(t)
	if _, err := migrations.UpTo(ctx, 20261228040817); err != nil {
		t.Fatal(err)
	}
	q := sqlcgen.New(pool)
	owner, now := sessionOwner(t, q)
	live := sessionParams(owner.ID, 1, now)
	if err := q.CreateSession(ctx, live); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `CREATE OR REPLACE VIEW public.sessions AS
 SELECT id, token_hash, csrf_hash, owner_id, created_at, updated_at, expires_at
 FROM public.owner_sessions WHERE expires_at < created_at`); err != nil {
		t.Fatal(err)
	}
	table := sessionSchema(t, pool, "owner_sessions")
	view := sessionSchema(t, pool, "sessions")
	if _, err := migrations.Down(ctx); err == nil || !strings.Contains(err.Error(), "expected the owner session compatibility view") {
		t.Fatalf("Down with filtered view = %v, want compatibility view error", err)
	}
	if sessionSchema(t, pool, "owner_sessions") != table || sessionSchema(t, pool, "sessions") != view || legacyRows(t, pool) != "[]" {
		t.Fatal("failed rollback changed the table or filtered view")
	}
	checkSession(t, q, live, now, true)
}

func TestOwnerSessionsRoundTrip(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	pool, migrations := sessionMigrations(t)
	if _, err := migrations.UpTo(ctx, 10); err != nil {
		t.Fatal(err)
	}
	original := sessionSchema(t, pool, "sessions")
	renamed := strings.ReplaceAll(original, "sessions", "owner_sessions")
	q := sqlcgen.New(pool)
	owner, now := sessionOwner(t, q)
	live := sessionParams(owner.ID, 1, now)
	expired := sessionParams(owner.ID, 2, now.Add(-time.Hour))
	legacyInsert(t, pool, live)
	legacyInsert(t, pool, expired)
	upgradeSessions(t, pool, migrations, renamed)
	checkSession(t, q, live, now, true)
	checkSession(t, q, expired, now, false)
	if n, err := q.DeleteExpiredSessions(ctx, now); err != nil || n != 1 {
		t.Fatalf("expired = %d, %v", n, err)
	}
	exerciseMixedSessions(t, pool, owner, now)
	survivor := sessionParams(owner.ID, 7, now)
	if err := q.CreateSession(ctx, survivor); err != nil {
		t.Fatal(err)
	}
	// Stop using the new queries before the old server rolls the schema back.
	before := legacyRows(t, pool)
	if _, err := migrations.Down(ctx); err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(original, sessionSchema(t, pool, "sessions")); diff != "" {
		t.Fatalf("Down schema (-want +got): %s", diff)
	}
	if legacyRows(t, pool) != before {
		t.Fatal("Down changed session data")
	}
	legacyInsert(t, pool, sessionParams(owner.ID, 8, now))
	upgradeSessions(t, pool, migrations, renamed)
	checkSession(t, q, survivor, now, true)
	checkSession(t, q, live, now, false)
	if n, err := q.DeleteOwner(ctx, owner.ID); err != nil || n != 1 {
		t.Fatalf("delete owner = %d, %v", n, err)
	}
	if legacyRows(t, pool) != "[]" {
		t.Fatal("owner deletion left sessions")
	}
}

func sessionOwner(t *testing.T, q *sqlcgen.Queries) (sqlcgen.CreateOwnerRow, time.Time) {
	t.Helper()
	now := time.Date(2026, 12, 28, 12, 0, 0, 123000, time.UTC)
	owner, err := q.CreateOwner(t.Context(), sqlcgen.CreateOwnerParams{
		ID:    uuid.MustParse("019b0000-0000-7000-8000-000000000001"),
		Email: "test@example.org", EmailKey: "test@example.org", Now: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	return owner, now
}

func upgradeSessions(t *testing.T, pool *pgxpool.Pool, migrations *goose.Provider, renamed string) {
	t.Helper()
	before := legacyRows(t, pool)
	if _, err := migrations.UpTo(t.Context(), 20261228040817); err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(renamed, sessionSchema(t, pool, "owner_sessions")); diff != "" {
		t.Fatalf("Up schema (-want +got): %s", diff)
	}
	if legacyRows(t, pool) != before {
		t.Fatal("Up changed session data")
	}
}

func sessionParams(owner uuid.UUID, key byte, now time.Time) sqlcgen.CreateSessionParams {
	id := owner
	id[15] = key
	return sqlcgen.CreateSessionParams{ID: id, OwnerID: owner, TokenHash: bytes.Repeat([]byte{key}, 32), CsrfHash: bytes.Repeat([]byte{key + 10}, 32), Now: now, ExpiresAt: now.Add(time.Hour)}
}

func legacyInsert(t *testing.T, pool *pgxpool.Pool, s sqlcgen.CreateSessionParams) {
	t.Helper()
	_, err := pool.Exec(t.Context(), `INSERT INTO sessions (id,token_hash,csrf_hash,owner_id,created_at,updated_at,expires_at)
 VALUES ($1,$2,$3,$4,$5,$5,$6)`, s.ID, s.TokenHash, s.CsrfHash, s.OwnerID, s.Now, s.ExpiresAt)
	if err != nil {
		t.Fatal(err)
	}
}

func checkSession(t *testing.T, q *sqlcgen.Queries, s sqlcgen.CreateSessionParams, now time.Time, want bool) {
	t.Helper()
	got, err := q.GetSessionByTokenHash(t.Context(), sqlcgen.GetSessionByTokenHashParams{TokenHash: s.TokenHash, Now: now})
	if !want {
		if !db.IsNoRows(err) {
			t.Fatalf("expected no session, got error %v", err)
		}
		return
	}
	if err != nil || got.SessionID != s.ID || got.OwnerID != s.OwnerID || !bytes.Equal(got.CsrfHash, s.CsrfHash) || !got.ExpiresAt.Equal(s.ExpiresAt) {
		t.Fatalf("session lookup mismatch: %v", err)
	}
}

func exerciseMixedSessions(t *testing.T, pool *pgxpool.Pool, owner sqlcgen.CreateOwnerRow, now time.Time) {
	t.Helper()
	ctx := t.Context()
	q := sqlcgen.New(pool)
	old := sessionParams(owner.ID, 3, now)
	legacyInsert(t, pool, old)
	checkSession(t, q, old, now, true)
	if err := q.DeleteSessionByTokenHash(ctx, old.TokenHash); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM sessions WHERE token_hash=$1", old.TokenHash).Scan(&count); err != nil || count != 0 {
		t.Fatalf("legacy lookup after logout = %d, %v", count, err)
	}
	current := sessionParams(owner.ID, 4, now)
	if err := q.CreateSession(ctx, current); err != nil {
		t.Fatal(err)
	}
	var csrf []byte
	if err := pool.QueryRow(ctx, "SELECT csrf_hash FROM sessions WHERE token_hash=$1 AND expires_at>$2", current.TokenHash, now).Scan(&csrf); err != nil || !bytes.Equal(csrf, current.CsrfHash) {
		t.Fatalf("legacy lookup mismatch: %v", err)
	}
	if _, err := pool.Exec(ctx, "DELETE FROM sessions WHERE token_hash=$1", current.TokenHash); err != nil {
		t.Fatal(err)
	}
	checkSession(t, q, current, now, false)
	keep := sessionParams(owner.ID, 5, now)
	legacyInsert(t, pool, keep)
	if err := q.DeleteOtherSessions(ctx, sqlcgen.DeleteOtherSessionsParams{OwnerID: owner.ID, Keep: keep.TokenHash}); err != nil {
		t.Fatal(err)
	}
	checkSession(t, q, keep, now, true)
	checkSession(t, q, sessionParams(owner.ID, 1, now), now, false)
	if _, err := auth.ResetPassword(ctx, pool, owner.Email, false, now); err != nil {
		t.Fatal(err)
	}
	if legacyRows(t, pool) != "[]" {
		t.Fatal("password reset left sessions")
	}
}
