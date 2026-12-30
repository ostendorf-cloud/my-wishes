// SPDX-License-Identifier: Apache-2.0

package owner

import (
	"bytes"
	"context"
	"errors"
	"io"
	"time"

	"github.com/google/uuid"

	"github.com/ostendorf-cloud/my-wishes/internal/api/gen"
	"github.com/ostendorf-cloud/my-wishes/internal/listpdf"
	"github.com/ostendorf-cloud/my-wishes/internal/picture"
	"github.com/ostendorf-cloud/my-wishes/internal/problem"
)

var errPDFLimit = &problem.Error{Code: gen.PayloadTooLarge, Title: "The list is too large to print"}

// ExportListPdf is the only export path that can include the current guest link.
func (s *Service) ExportListPdf(ctx context.Context, req gen.ExportListPdfRequestObject) (gen.ExportListPdfResponseObject, error) {
	if req.Body == nil {
		return nil, problem.ErrValidation
	}
	locale := "en-US"
	if req.Body.Locale != nil {
		locale = string(*req.Body.Locale)
	}
	data, err := s.export(ctx, req.ListId, locale, req.Body.IncludeShareQr != nil && *req.Body.IncludeShareQr)
	if err != nil {
		return nil, err
	}
	return gen.ExportListPdf200ApplicationpdfResponse{Body: bytes.NewReader(data), ContentLength: int64(len(data)), Headers: gen.ExportListPdf200ResponseHeaders{
		CacheControl: "no-store", ContentDisposition: `attachment; filename="wish-list.pdf"`,
	}}, nil
}

// ListPDF keeps the guest credential out of assistant responses.
func (s *Service) ListPDF(ctx context.Context, id uuid.UUID, locale string) ([]byte, error) {
	return s.export(ctx, id, locale, false)
}

func (s *Service) export(ctx context.Context, id uuid.UUID, locale string, include bool) ([]byte, error) {
	if locale != "en-US" && locale != "de-DE" {
		return nil, problem.Invalid(problem.Field("locale", gen.InvalidFormat))
	}
	owner, err := ownerID(ctx)
	if err != nil {
		return nil, err
	}
	if ok, wait := s.exports.Allow(owner.String()); !ok {
		return nil, problem.RateLimited(wait)
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	detail, err := s.readList(ctx, id)
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return nil, errPDFLimit
	}
	if err != nil {
		return nil, err
	}
	l := detail.List
	share := ""
	if include {
		if l.ShareToken == nil || s.appOrigin == "" {
			return nil, problem.Invalid(problem.Field("include_share_qr", gen.InvalidFormat))
		}
		share = s.appOrigin + "/s/" + *l.ShareToken
	}
	list := listpdf.List{Title: l.Title, Occasion: l.Occasion, Greeting: l.Greeting}
	if l.EventDate != nil {
		list.Date = l.EventDate.Time
	}
	for _, w := range detail.Wishes {
		if w.Archived {
			continue
		}
		item := listpdf.Wish{Title: w.Title, Shop: w.Shop, URL: w.Url, Note: w.Description, Currency: w.Currency, Price: w.PriceCents, Priority: w.Priority}
		if w.HasPicture || w.ImageId != nil {
			item.Picture = func(ctx context.Context) []byte { return s.printPicture(ctx, w) }
		}
		list.Wishes = append(list.Wishes, item)
	}
	data, err := listpdf.Render(ctx, list, locale, share)
	if errors.Is(ctx.Err(), context.DeadlineExceeded) || errors.Is(err, listpdf.ErrLimit) {
		return nil, errPDFLimit
	}
	if errors.Is(err, picture.ErrBusy) {
		return nil, problem.RateLimited(busyRetry)
	}
	if errors.Is(err, listpdf.ErrGlyph) {
		p := problem.Invalid(problem.Field("pdf_text", gen.InvalidFormat))
		p.Detail = "The PDF font cannot display all characters in this list."
		return nil, p
	}
	if err != nil {
		return nil, internal("render list", err)
	}
	return data, nil
}

func (s *Service) printPicture(ctx context.Context, w gen.Wish) []byte {
	if w.HasPicture {
		res, err := s.GetWishPicture(ctx, gen.GetWishPictureRequestObject{WishId: w.Id})
		if a, ok := res.(pictureAnswer); err == nil && ok {
			return a.Body
		}
	} else if w.ImageId != nil {
		res, err := s.GetImage(ctx, gen.GetImageRequestObject{ImageId: *w.ImageId})
		if a, ok := res.(imageResponse); err == nil && ok && a.ContentLength <= picture.MaxBytes {
			data, err := io.ReadAll(io.LimitReader(a.Body, picture.MaxBytes+1))
			if err == nil {
				return data
			}
		}
	}
	return nil
}
