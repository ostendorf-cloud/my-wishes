// SPDX-License-Identifier: Apache-2.0

package db

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ostendorf-cloud/accounts-go"

	"github.com/ostendorf-cloud/my-wishes/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/my-wishes/internal/db/sqlcgen/shared"
)

//go:embed cutover/lock.sql
var lockCutover string

//go:embed cutover/preflight.sql
var checkSubjects string

//go:embed cutover/prepare.sql
var prepareSessions string

//go:embed cutover/import.sql
var importAccounts string

//go:embed cutover/verify.sql
var verifyBindings string

// FactorReader opens an enrollment with the configured initial key.
type FactorReader interface {
	Open(uuid.UUID, []byte) ([]byte, error)
}

// Cutover serializes both migration histories and the one-time transfer.
// The dedicated connection releases the lock on close, including on failure.
func Cutover(ctx context.Context, url string, logger *slog.Logger, key FactorReader, opts ...Option) error {
	pool, err := Connect(ctx, url, opts...)
	if err != nil {
		return err
	}
	defer pool.Close()
	lock, err := pgx.ConnectConfig(ctx, pool.Config().ConnConfig)
	if err != nil {
		return fmt.Errorf("connect migration lock: %w", err)
	}
	defer func() { _ = lock.Close(context.WithoutCancel(ctx)) }()
	if _, err = lock.Exec(ctx, lockCutover); err != nil {
		return fmt.Errorf("lock account cutover: %w", err)
	}
	if _, err = lock.Exec(ctx, checkSubjects); err != nil {
		return fmt.Errorf("check provider subjects: %w", err)
	}
	if err = Migrate(ctx, url, logger, opts...); err != nil {
		return err
	}
	if _, err = lock.Exec(ctx, prepareSessions); err != nil {
		return fmt.Errorf("prepare shared sessions: %w", err)
	}
	if err = accounts.Migrate(ctx, pool); err != nil {
		return fmt.Errorf("migrate accounts: %w", err)
	}
	err = pgx.BeginFunc(ctx, lock, func(tx pgx.Tx) error {
		q := sqlcgen.New(tx)
		complete, err := q.AccountImportComplete(ctx)
		if err != nil {
			return fmt.Errorf("read import history: %w", err)
		}
		if complete {
			return checkActivation(ctx, tx, key)
		}
		if _, err = tx.Exec(ctx, importAccounts); err != nil {
			return fmt.Errorf("copy owner credentials: %w", err)
		}
		if err = checkActivation(ctx, tx, key); err != nil {
			return err
		}
		id, err := uuid.NewV7()
		if err != nil {
			return fmt.Errorf("create import id: %w", err)
		}
		return q.RecordAccountImport(ctx, id)
	})
	if err != nil {
		return fmt.Errorf("import accounts: %w", err)
	}
	return nil
}

// RequireAccounts checks the import before allowing application writes.
func RequireAccounts(ctx context.Context, pool *pgxpool.Pool) error {
	complete, err := sqlcgen.New(pool).AccountImportComplete(ctx)
	if err != nil {
		return fmt.Errorf("read import history: %w", err)
	}
	if !complete {
		return errors.New("account import incomplete")
	}
	return checkBindings(ctx, pool)
}

func checkBindings(ctx context.Context, q sqlcgen.DBTX) error {
	var ok bool
	if err := q.QueryRow(ctx, verifyBindings).Scan(&ok); err != nil {
		return fmt.Errorf("check account bindings: %w", err)
	}
	if !ok {
		return errors.New("missing owner projection or refusal key binding")
	}
	return nil
}

func checkActivation(ctx context.Context, conn sqlcgen.DBTX, key FactorReader) error {
	if err := checkBindings(ctx, conn); err != nil {
		return err
	}
	return CheckAccountKey(ctx, conn, key)
}

// CheckAccountKey verifies every active enrollment before serving requests.
// Operator recovery remains available without the key.
func CheckAccountKey(ctx context.Context, conn sqlcgen.DBTX, key FactorReader) error {
	q := shared.New(conn)
	page := shared.ConfirmedFactorSecretsParams{PageSize: 100}
	for {
		rows, err := q.ConfirmedFactorSecrets(ctx, page)
		if err != nil {
			return fmt.Errorf("read confirmed factors: %w", err)
		}
		for _, row := range rows {
			if key == nil {
				return errors.New("confirmed factors require a TOTP key")
			}
			if row.KeyVersion != "initial" {
				return errors.New("unknown confirmed factor key version")
			}
			secret, err := key.Open(row.AccountID, row.SecretCiphertext)
			clear(secret)
			if err != nil {
				return errors.New("configured TOTP key cannot open confirmed factor")
			}
			page.AfterID = row.AccountID
		}
		if len(rows) < int(page.PageSize) {
			return nil
		}
	}
}
