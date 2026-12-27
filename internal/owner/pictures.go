// SPDX-License-Identifier: Apache-2.0

package owner

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/ostendorf-cloud/my-wishes/internal/api/gen"
	"github.com/ostendorf-cloud/my-wishes/internal/auth"
	"github.com/ostendorf-cloud/my-wishes/internal/db"
	"github.com/ostendorf-cloud/my-wishes/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/my-wishes/internal/picture"
	"github.com/ostendorf-cloud/my-wishes/internal/preview"
	"github.com/ostendorf-cloud/my-wishes/internal/problem"
)

const (
	// uploadLimit is how many pictures one owner may upload in uploadWindow. Each one costs memory,
	// and one that has to be turned also a few seconds that every owner shares.
	uploadLimit  = 30
	uploadWindow = 10 * time.Minute
	// busyRetry is what an upload is told to wait after it found no turn.
	busyRetry = 10 * time.Second
)

// pictureAnswer is the answer of GetWishPicture. It writes the headers of internal/picture, which the
// generated response types do not know (Content-Disposition and the 304 without a body).
type pictureAnswer struct{ picture.Response }

func (a pictureAnswer) VisitGetWishPictureResponse(w http.ResponseWriter) error {
	return a.Write(w)
}

// SetWishPicture stores the body as the picture of a wish. The new object is written first and the
// row changed second, so a failed upload leaves the old picture. The old object goes after the commit.
func (s *Service) SetWishPicture(ctx context.Context, req gen.SetWishPictureRequestObject) (gen.SetWishPictureResponseObject, error) {
	owner, err := ownerID(ctx)
	if err != nil {
		return nil, err
	}
	if s.pictures == nil {
		return nil, problem.ErrPicturesOff
	}
	// Before the body is read, so that an owner over the limit costs no memory and no turn.
	if ok, wait := s.uploads.Allow(owner.String()); !ok {
		return nil, problem.RateLimited(wait)
	}
	// The wish is looked at before a byte is stored: another owner's wish never costs an object.
	if _, err := s.q.GetWishImageKey(ctx, sqlcgen.GetWishImageKeyParams{ID: req.WishId, OwnerID: owner}); db.IsNoRows(err) {
		return nil, problem.ErrNotFound
	} else if err != nil {
		return nil, internal("get wish", err)
	}
	img, err := picture.Inspect(req.Body)
	if err != nil {
		return nil, pictureError(err)
	}
	row, err := s.storePicture(ctx, owner, req.WishId, img)
	if errors.Is(err, errClean) {
		return nil, pictureError(err)
	}
	if err != nil {
		return nil, err
	}
	return gen.SetWishPicture200JSONResponse(s.toWish(row)), nil
}

// SetWishPictureFromLink fetches the file at a link once and stores it like an upload. The address is
// not stored. Every failure of the link gives the same answer, so a call cannot probe the network.
func (s *Service) SetWishPictureFromLink(ctx context.Context, req gen.SetWishPictureFromLinkRequestObject) (gen.SetWishPictureFromLinkResponseObject, error) {
	owner, err := ownerID(ctx)
	if err != nil {
		return nil, err
	}
	if s.pictures == nil {
		return nil, problem.ErrPicturesOff
	}
	if req.Body == nil {
		return nil, problem.Invalid(problem.Field("body", gen.Required))
	}
	link := req.Body.PictureUrl
	if err := preview.CheckURL(link); err != nil {
		return nil, problem.Invalid(problem.Field("picture_url", gen.InvalidFormat))
	}
	// The call costs an outbound request and the processing of a picture, so both limits count.
	for _, l := range []*auth.Limiter{s.limiter, s.uploads} {
		if ok, wait := l.Allow(owner.String()); !ok {
			return nil, problem.RateLimited(wait)
		}
	}
	// Before the request leaves: another owner's wish never costs a fetch.
	if _, err := s.q.GetWishImageKey(ctx, sqlcgen.GetWishImageKeyParams{ID: req.WishId, OwnerID: owner}); db.IsNoRows(err) {
		return nil, problem.ErrNotFound
	} else if err != nil {
		return nil, internal("get wish", err)
	}
	if s.previews == nil {
		return nil, problem.ErrPictureLinkFailed
	}
	data, err := s.previews.FetchPicture(ctx, link, picture.MaxBytes)
	if err != nil {
		return nil, s.pictureLinkError(ctx, link, err)
	}
	img, err := picture.Inspect(bytes.NewReader(data))
	if err != nil {
		return nil, s.pictureLinkError(ctx, link, err)
	}
	row, err := s.storePicture(ctx, owner, req.WishId, img)
	switch {
	case errors.Is(err, picture.ErrBusy):
		return nil, problem.RateLimited(busyRetry)
	case errors.Is(err, picture.ErrUnsupported), errors.Is(err, picture.ErrUnreadable), errors.Is(err, picture.ErrDimensions),
		errors.Is(err, picture.ErrTooLarge):
		return nil, s.pictureLinkError(ctx, link, err)
	case errors.Is(err, errClean):
		return nil, problem.ErrInternal.WithCause(err)
	case err != nil:
		return nil, err
	}
	return gen.SetWishPictureFromLink200JSONResponse(s.toWish(row)), nil
}

// pictureLinkError logs why a picture link failed and returns the one answer for it.
func (s *Service) pictureLinkError(ctx context.Context, link string, cause error) error {
	// The host only: the path and the query of a link can hold what the owner did not mean to log.
	s.log.InfoContext(ctx, "picture link failed", "host", hostOf(link), "error", cause)
	return problem.ErrPictureLinkFailed.WithCause(cause)
}

// errClean marks an error of picture.Clean, which each caller answers in its own way.
var errClean = errors.New("clean the picture")

// storePicture cleans an inspected picture, stores it and makes it the picture of the wish. The new
// object is written first and the row changed second, so a failure leaves the old picture. The old
// object goes after the commit.
func (s *Service) storePicture(ctx context.Context, owner, wishID uuid.UUID, img picture.Image) (wishRow, error) {
	var row wishRow
	// The store gets the picture without the place, the device and the time it was taken.
	img, err := picture.Clean(ctx, img)
	if err != nil {
		return row, fmt.Errorf("%w: %w", errClean, err)
	}
	key, err := picture.NewKey()
	if err != nil {
		return row, problem.ErrInternal.WithCause(err)
	}
	if err := s.pictures.Put(ctx, key, img.Type, img.Data); err != nil {
		return row, internal("store the picture", err)
	}
	var old string
	err = db.InTx(ctx, s.pool, func(q *sqlcgen.Queries) error {
		var err error
		old, err = q.LockWishImageKey(ctx, sqlcgen.LockWishImageKeyParams{ID: wishID, OwnerID: owner})
		if db.IsNoRows(err) {
			return problem.ErrNotFound
		}
		if err != nil {
			return internal("lock wish", err)
		}
		set, err := q.SetWishImageKey(ctx, sqlcgen.SetWishImageKeyParams{
			ID: wishID, OwnerID: owner, ImageKey: key, Now: s.now(),
		})
		row = wishRow(set)
		if err != nil {
			return internal("set the picture", err)
		}
		return nil
	})
	if err != nil {
		// The row does not point at the new object: take it back out of the store.
		s.deleteObjects(ctx, key)
		return wishRow{}, err
	}
	s.deleteObjects(ctx, old)
	return row, nil
}

// DeleteWishPicture removes the picture of a wish. A wish without one answers the same.
func (s *Service) DeleteWishPicture(ctx context.Context, req gen.DeleteWishPictureRequestObject) (gen.DeleteWishPictureResponseObject, error) {
	owner, err := ownerID(ctx)
	if err != nil {
		return nil, err
	}
	if s.pictures == nil {
		return nil, problem.ErrPicturesOff
	}
	var old string
	var row wishRow
	err = db.InTx(ctx, s.pool, func(q *sqlcgen.Queries) error {
		var err error
		old, err = q.LockWishImageKey(ctx, sqlcgen.LockWishImageKeyParams{ID: req.WishId, OwnerID: owner})
		if db.IsNoRows(err) {
			return problem.ErrNotFound
		}
		if err != nil {
			return internal("lock wish", err)
		}
		if old == "" {
			// Nothing to remove, and nothing to change: the time of the wish stays.
			w, err := q.GetWish(ctx, sqlcgen.GetWishParams{ID: req.WishId, OwnerID: owner})
			if err != nil {
				return internal("get wish", err)
			}
			row = wishRow(w)
			return nil
		}
		set, err := q.SetWishImageKey(ctx, sqlcgen.SetWishImageKeyParams{
			ID: req.WishId, OwnerID: owner, ImageKey: "", Now: s.now(),
		})
		row = wishRow(set)
		if err != nil {
			return internal("remove the picture", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.deleteObjects(ctx, old)
	return gen.DeleteWishPicture200JSONResponse(s.toWish(row)), nil
}

// GetWishPicture sends the picture of a wish of the owner. The lookup is the access check: a wish of
// another owner, a wish without a picture and an object that is gone give the same 404.
func (s *Service) GetWishPicture(ctx context.Context, req gen.GetWishPictureRequestObject) (gen.GetWishPictureResponseObject, error) {
	owner, err := ownerID(ctx)
	if err != nil {
		return nil, err
	}
	if s.pictures == nil {
		return nil, problem.ErrPicturesOff
	}
	key, err := s.q.GetWishImageKey(ctx, sqlcgen.GetWishImageKeyParams{ID: req.WishId, OwnerID: owner})
	if db.IsNoRows(err) {
		return nil, problem.ErrNotFound
	}
	if err != nil {
		return nil, internal("get the picture key", err)
	}
	var inm string
	if req.Params.IfNoneMatch != nil {
		inm = *req.Params.IfNoneMatch
	}
	res, err := picture.Serve(ctx, s.pictures, key, inm, s.log)
	if errors.Is(err, picture.ErrNotFound) {
		return nil, problem.ErrNotFound
	}
	if err != nil {
		return nil, internal("serve the picture", err)
	}
	return pictureAnswer{res}, nil
}

// pictureError turns the refusal of picture.Inspect or picture.Clean into the answer.
func pictureError(err error) error {
	var tooLarge *http.MaxBytesError
	field := func(code gen.FieldErrorCode) error { return problem.Invalid(problem.Field("picture", code)) }
	switch {
	case errors.As(err, &tooLarge), errors.Is(err, picture.ErrTooLarge):
		return problem.ErrPayloadTooLarge
	case errors.Is(err, picture.ErrEmpty):
		return field(gen.Required)
	case errors.Is(err, picture.ErrUnsupported):
		return field(gen.UnsupportedType)
	case errors.Is(err, picture.ErrUnreadable):
		return field(gen.InvalidFormat)
	case errors.Is(err, picture.ErrDimensions):
		return field(gen.OutOfRange)
	case errors.Is(err, picture.ErrBusy):
		return problem.RateLimited(busyRetry)
	default:
		return problem.ErrInternal.WithCause(err)
	}
}

// deleteObjects removes objects after the database changed. A failure is logged and leaves an
// orphan: nothing refers to the object any more, and the answer to the owner is already decided.
func (s *Service) deleteObjects(ctx context.Context, keys ...string) {
	if s.pictures == nil {
		return
	}
	// The request may be over by now: the delete must not depend on it.
	ctx = context.WithoutCancel(ctx)
	for _, key := range keys {
		if key == "" {
			continue
		}
		if err := s.pictures.Delete(ctx, key); err != nil {
			s.log.WarnContext(ctx, "delete picture object", "error", err)
		}
	}
}
