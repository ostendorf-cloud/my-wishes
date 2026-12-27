// SPDX-License-Identifier: Apache-2.0

package owner

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/ostendorf-cloud/my-wishes/internal/api/gen"
	"github.com/ostendorf-cloud/my-wishes/internal/auth"
	"github.com/ostendorf-cloud/my-wishes/internal/picture/picturetest"
	"github.com/ostendorf-cloud/my-wishes/internal/problem"
)

// unread is a body that fails the test when it is read.
type unread struct{ t *testing.T }

func (u unread) Read([]byte) (int, error) {
	u.t.Error("the body of a refused upload was read")
	return 0, errors.New("not to be read")
}

// The limit is checked first: without a database, a call that went on would fail.
func TestSetWishPictureRefusesAnOwnerOverTheLimitBeforeItReads(t *testing.T) {
	t.Parallel()
	now := time.Date(2030, 1, 1, 12, 0, 0, 0, time.UTC)
	s := New(Options{Pictures: &picturetest.Memory{}, Now: func() time.Time { return now }})
	owner := uuid.New()
	for range uploadLimit {
		s.uploads.Allow(owner.String())
	}
	ctx := auth.WithSession(context.Background(), auth.Session{OwnerID: owner})

	_, err := s.SetWishPicture(ctx, gen.SetWishPictureRequestObject{WishId: uuid.New(), Body: unread{t}})
	var p *problem.Error
	if !errors.As(err, &p) || p.Code != gen.RateLimited {
		t.Fatalf("SetWishPicture() error = %v, want rate_limited", err)
	}
	if got := p.Header.Get("Retry-After"); got != "601" {
		t.Errorf("Retry-After = %q, want 601", got)
	}
}
