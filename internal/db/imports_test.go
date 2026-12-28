// SPDX-License-Identifier: Apache-2.0

package db_test

import (
	"strings"
	"testing"

	"github.com/ostendorf-cloud/my-wishes/internal/db/sqlcgen"
)

func TestAccountImportHistory(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	pool, migrations := sessionMigrations(t)
	if _, err := migrations.UpTo(ctx, 20261228040817); err != nil {
		t.Fatal(err)
	}
	q := sqlcgen.New(pool)
	owner, now := sessionOwner(t, q)
	if err := q.CreateSession(ctx, sessionParams(owner.ID, 1, now)); err != nil {
		t.Fatal(err)
	}
	before := legacyRows(t, pool)
	for attempt := range 2 {
		if _, err := migrations.UpTo(ctx, 20261228190200); err != nil {
			t.Fatal(err)
		}
		var empty bool
		if err := pool.QueryRow(ctx, "SELECT NOT EXISTS (SELECT 1 FROM account_imports)").Scan(&empty); err != nil || !empty {
			t.Fatalf("new history empty = %v, error %v", empty, err)
		}
		if attempt == 0 {
			if _, err := migrations.Down(ctx); err != nil {
				t.Fatal(err)
			}
			var absent bool
			if err := pool.QueryRow(ctx, "SELECT to_regclass('public.account_imports') IS NULL").Scan(&absent); err != nil || !absent {
				t.Fatalf("history absent = %v, error %v", absent, err)
			}
		}
		if legacyRows(t, pool) != before {
			t.Fatal("history migration changed sessions")
		}
	}
	const record = "INSERT INTO account_imports (id,name,created_at,updated_at) VALUES ($1,$2,$3,$3)"
	if _, err := pool.Exec(ctx, record, owner.ID, "unexpected", now); err == nil || !strings.Contains(err.Error(), "23514") {
		t.Fatalf("unexpected import name: %v", err)
	}
	if _, err := pool.Exec(ctx, record, owner.ID, "owner_accounts", now); err != nil {
		t.Fatal(err)
	}
	if _, err := migrations.Down(ctx); err == nil || !strings.Contains(err.Error(), "cannot discard account import history") {
		t.Fatalf("Down with history: %v", err)
	}
	var kept bool
	if err := pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM account_imports WHERE id=$1 AND name='owner_accounts')", owner.ID).Scan(&kept); err != nil || !kept {
		t.Fatalf("history retained = %v, error %v", kept, err)
	}
}
