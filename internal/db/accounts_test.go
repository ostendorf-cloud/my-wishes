// SPDX-License-Identifier: Apache-2.0

package db_test

import (
	"strings"
	"testing"

	"github.com/ostendorf-cloud/accounts-go"

	"github.com/ostendorf-cloud/my-wishes/internal/db/dbtest"
	"github.com/ostendorf-cloud/my-wishes/internal/db/sqlcgen"
)

func TestAccountsMigrationAfterSessionViewRetirement(t *testing.T) {
	t.Parallel()
	pool := sessionPool(t, dbtest.NewMigrated(t))
	ctx := t.Context()
	q := sqlcgen.New(pool)
	owner, now := sessionOwner(t, q)
	live := sessionParams(owner.ID, 1, now)
	if err := q.CreateSession(ctx, live); err != nil {
		t.Fatal(err)
	}
	before := sessionSchema(t, pool, "owner_sessions")
	var history string
	const versions = "SELECT json_agg(v ORDER BY id)::text FROM goose_db_version v"
	if err := pool.QueryRow(ctx, versions).Scan(&history); err != nil {
		t.Fatal(err)
	}
	if err := accounts.Migrate(ctx, pool); err == nil || !strings.Contains(err.Error(), "accounts tables already exist") {
		t.Fatalf("expected accounts-go to reject the compatibility view, got %v", err)
	}
	checkSession(t, q, live, now, true)
	if _, err := pool.Exec(ctx, "DROP VIEW public.sessions"); err != nil {
		t.Fatal(err)
	}
	if err := accounts.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	checkSession(t, q, live, now, true)
	var after string
	if err := pool.QueryRow(ctx, versions).Scan(&after); err != nil || after != history {
		t.Fatalf("app migration history changed: %v", err)
	}
	if sessionSchema(t, pool, "owner_sessions") != before {
		t.Fatal("accounts migration changed owner_sessions")
	}
	var ok bool
	err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM accounts_go_version WHERE version_id>0 AND is_applied)
 AND (SELECT count(*) FROM pg_attribute WHERE attrelid='public.sessions'::regclass
      AND ((attname='account_id' AND atttypid='uuid'::regtype)
        OR (attname='revoked_at' AND atttypid='timestamptz'::regtype))) = 2
 AND EXISTS (SELECT 1 FROM pg_index i JOIN pg_attribute a ON a.attrelid=i.indrelid AND a.attnum=i.indkey[0]
 WHERE i.indrelid='public.sessions'::regclass AND a.attname='token_hash' AND i.indisunique AND i.indnkeyatts=1 AND i.indpred IS NULL)`).Scan(&ok)
	if err != nil || !ok {
		t.Fatalf("accounts schema or history missing: %v", err)
	}
}
