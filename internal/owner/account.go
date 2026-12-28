// SPDX-License-Identifier: Apache-2.0

package owner

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/ostendorf-cloud/my-wishes/internal/api/gen"
	"github.com/ostendorf-cloud/my-wishes/internal/auth"
	"github.com/ostendorf-cloud/my-wishes/internal/db"
	"github.com/ostendorf-cloud/my-wishes/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/my-wishes/internal/db/sqlcgen/shared"
	"github.com/ostendorf-cloud/my-wishes/internal/objectstore"
	"github.com/ostendorf-cloud/my-wishes/internal/problem"
	"github.com/ostendorf-cloud/my-wishes/internal/reqctx"
)

// Account is what the deletion of an account needs from the sign-in.
type Account interface {
	// ConfirmAccountDeletion refuses a deletion that the owner of the session did not confirm.
	ConfirmAccountDeletion(ctx context.Context, body *gen.AccountDeletion) error
	// Cookies are the cookie settings, to clear the cookies of the owner.
	Cookies() auth.Cookies
}

// DeleteAccount deletes the account of the owner with everything that belongs to it.
func (s *Service) DeleteAccount(ctx context.Context, req gen.DeleteAccountRequestObject) (gen.DeleteAccountResponseObject, error) {
	owner, err := ownerID(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.account.ConfirmAccountDeletion(ctx, req.Body); err != nil {
		return nil, err
	}
	var keys []string
	// The locks on the owner and the lists keep new lists and wishes out, so the third statement sees
	// every wish and waits for an upload that is still open.
	err = db.InTx(ctx, s.pool, func(q *sqlcgen.Queries) error {
		if _, err := q.LockOwner(ctx, owner); db.IsNoRows(err) {
			return problem.ErrUnauthenticated
		} else if err != nil {
			return internal("lock owner", err)
		}
		if _, err := q.LockListsOfOwner(ctx, owner); err != nil {
			return internal("lock lists", err)
		}
		var err error
		if keys, err = q.LockImageKeysOfOwner(ctx, owner); err != nil {
			return internal("lock wishes", err)
		}
		if _, err := q.DeleteOwner(ctx, owner); err != nil {
			return internal("delete owner", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.account.Cookies().ClearOwner(reqctx.Writer(ctx))
	s.deleteObjects(ctx, keys...)
	return gen.DeleteAccount204Response{}, nil
}

// CleanupAccount removes objects before committing the owner cascade. The shared
// worker can deliver the same request again after either commit or a restart.
func (s *Service) CleanupAccount(ctx context.Context, id uuid.UUID, _ time.Time) (bool, error) {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		active, err := shared.New(tx).LockAccountForPictures(ctx, id)
		if db.IsNoRows(err) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("lock account: %w", err)
		}
		if active {
			return errors.New("cannot clean up an active account")
		}
		q := sqlcgen.New(tx)
		if _, err := q.LockOwner(ctx, id); db.IsNoRows(err) {
			return nil
		} else if err != nil {
			return fmt.Errorf("lock owner: %w", err)
		}
		if _, err := q.LockListsOfOwner(ctx, id); err != nil {
			return fmt.Errorf("lock lists: %w", err)
		}
		keys, err := q.LockImageKeysOfOwner(ctx, id)
		if err != nil {
			return fmt.Errorf("lock wishes: %w", err)
		}
		tracked, err := q.TrackedPictures(ctx, id)
		if err != nil {
			return fmt.Errorf("list picture objects: %w", err)
		}
		seen := make(map[string]bool)
		for _, key := range append(keys, tracked...) {
			if key == "" || seen[key] {
				continue
			}
			seen[key] = true
			if s.pictures == nil {
				return errors.New("picture store required for account cleanup")
			}
			if err := s.pictures.Delete(ctx, key); err != nil && !errors.Is(err, objectstore.ErrNotFound) {
				return fmt.Errorf("delete picture: %w", err)
			}
		}
		if _, err := q.DeleteOwner(ctx, id); err != nil {
			return fmt.Errorf("delete owner: %w", err)
		}
		return nil
	})
	return err == nil, err
}
