// SPDX-License-Identifier: Apache-2.0

package listpdf

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
	"golang.org/x/image/draw"

	"github.com/ostendorf-cloud/my-wishes/internal/picture"
	"github.com/ostendorf-cloud/my-wishes/internal/picture/picturetest"
)

func TestPrint(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ locale, paper, details string }{
		{"en-US", "612.00 792.00", "€24.59 · Most wanted"},
		{"de-DE", "595.28 841.89", "24,59 € · Herzenswunsch"},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			price := int64(2459)
			w := Wish{Title: "Küche", Price: &price, Currency: "EUR", Priority: 2, URL: "https://example.com/book"}
			d := document{german: tc.locale == "de-DE"}
			if got := d.details(w); got != tc.details {
				t.Fatal(got)
			}
			list := List{Title: "Birthday"}
			data, err := Render(t.Context(), list, tc.locale, "")
			if err != nil || !bytes.Contains(data, []byte(tc.paper)) || bytes.Contains(data, []byte("/Subtype /Image")) {
				t.Fatalf("blank list: %v", err)
			}
			long := "https://example.com/" + strings.Repeat("W", 1980)
			list.Wishes = []Wish{w, {Title: "Idea", URL: "javascript:alert(1)"}, {Title: strings.Repeat("W", 200), Shop: strings.Repeat("W", 200), URL: long, Note: strings.Repeat("W", 4000), Priority: 1}}
			data, err = Render(t.Context(), list, tc.locale, "")
			if err != nil {
				t.Fatal(err)
			}
			if bytes.Count(data, []byte("/Type /Page\n")) != 2 || bytes.Count(data, []byte("/Subtype /Image")) != 1 || bytes.Contains(data, []byte("javascript")) || !bytes.Contains(data, []byte(long)) || !bytes.Contains(data, []byte(w.URL)) {
				t.Fatal("unexpected pagination, image or shop links")
			}
			again, err := Render(t.Context(), list, tc.locale, "")
			if err != nil || !bytes.Equal(data, again) {
				t.Fatal("rendering changed")
			}
		})
	}
}

func TestQRDestination(t *testing.T) {
	t.Parallel()
	for _, link := range []string{"https://example.com/s/demo", "https://example.com/shop?q=20%25&color=red"} {
		img, err := png.Decode(bytes.NewReader(qrImage(link).data))
		if err != nil {
			t.Fatal(err)
		}
		scaled := image.NewRGBA(image.Rect(0, 0, 500, 500))
		draw.NearestNeighbor.Scale(scaled, scaled.Bounds(), img, img.Bounds(), draw.Src, nil)
		b, err := gozxing.NewBinaryBitmapFromImage(scaled)
		if err != nil {
			t.Fatal(err)
		}
		result, err := qrcode.NewQRCodeReader().Decode(b, nil)
		if err != nil || result.GetText() != link {
			t.Fatalf("QR destination mismatch: %v", err)
		}
	}
}

func TestStoredPictures(t *testing.T) {
	t.Parallel()
	for name, data := range map[string][]byte{"jpeg": picturetest.JPEG(32, 16), "gif": picturetest.GIF(32, 16), "png": picturetest.PNG(32, 16), "webp": picturetest.WebPCorners(false)} {
		t.Run(name, func(t *testing.T) {
			g := thumbnail(data)
			if len(g.data) == 0 || g.w != 2*g.h {
				t.Fatal("missing or distorted thumbnail")
			}
		})
	}
	for _, data := range [][]byte{nil, []byte("broken"), picturetest.WebPLossless(9000, 9000)} {
		if thumbnail(data).data != nil {
			t.Fatal("invalid image accepted")
		}
	}
}

func TestExportLimits(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if data, err := Render(ctx, List{}, "en-US", ""); data != nil || !errors.Is(err, context.Canceled) {
		t.Fatal("ignored cancellation")
	}
	list := List{Title: "Large", Wishes: make([]Wish, 1000)}
	for _, char := range []string{"€", "W"} {
		for i := range list.Wishes {
			list.Wishes[i].Note = strings.Repeat(char, 4000)
		}
		if data, err := Render(t.Context(), list, "en-US", ""); data != nil || !errors.Is(err, ErrLimit) {
			t.Fatalf("large list: %v", err)
		}
	}
	out := output{ctx: t.Context()}
	if _, err := out.Write(make([]byte, maxBytes+1)); !errors.Is(err, ErrLimit) || out.buf.Len() != 0 {
		t.Fatal("accepted oversized output")
	}
}

func TestMissingGlyph(t *testing.T) {
	t.Parallel()
	for _, locale := range []string{"en-US", "de-DE"} {
		for name, w := range map[string]Wish{
			"title":   {Title: "茶杯"},
			"note":    {Title: "Tea", Note: "Küche and 茶"},
			"address": {Title: "Tea", URL: "https://example.com/" + strings.Repeat("x", 180) + "杯"},
		} {
			t.Run(locale+"/"+name, func(t *testing.T) {
				data, err := Render(t.Context(), List{Title: "Gifts", Wishes: []Wish{w}}, locale, "")
				if !errors.Is(err, ErrGlyph) || data != nil {
					t.Fatalf("got %d bytes, error %v", len(data), err)
				}
			})
		}
	}
}

// Signal when the decoder starts selecting on cancellation.
type waitingContext struct {
	context.Context
	waiting chan struct{}
}

func withWaiting(ctx context.Context, waiting chan struct{}) context.Context {
	return waitingContext{ctx, waiting}
}

func (c waitingContext) Done() <-chan struct{} {
	select {
	case c.waiting <- struct{}{}:
	default:
	}
	return c.Context.Done()
}

func TestThumbnailPanicReleasesDecodeTurn(t *testing.T) {
	const sentinel = "decoder panic"
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	func() {
		defer func() {
			if got := recover(); got != sentinel {
				t.Fatalf("recovered %v, want %v", got, sentinel)
			}
		}()
		_, err := decodeThumbnail(ctx, nil, func([]byte) graphic {
			waiting := make(chan struct{}, 1)
			go func() {
				release, err := picture.AcquireDecodeTurn(withWaiting(ctx, waiting))
				if err == nil {
					release()
				}
				done <- err
			}()
			select {
			case <-waiting:
			case <-ctx.Done():
				t.Fatal("second decoder did not reach the turn")
			}
			panic(sentinel)
		})
		t.Fatalf("decoder returned without panic, err = %v", err)
	}()

	if err := <-done; err != nil {
		t.Fatalf("waiting decoder after panic: %v", err)
	}
}

func TestParallelExportsWaitForDecode(t *testing.T) {
	release, err := picture.AcquireDecodeTurn(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	release = sync.OnceFunc(release)
	t.Cleanup(release)
	data := picturetest.JPEG(32, 16)
	wish := Wish{Title: "Book", Picture: func(context.Context) []byte { return data }}
	list := List{Title: "Gifts", Wishes: []Wish{wish, wish}}
	type result struct {
		data []byte
		err  error
	}
	start := func(ctx context.Context) <-chan result {
		t.Helper()
		done := make(chan result, 1)
		wait := make(chan struct{}, 1)
		go func() {
			pdf, err := Render(withWaiting(ctx, wait), list, "en-US", "")
			done <- result{pdf, err}
		}()
		select {
		case <-wait:
		case <-done:
			t.Fatal("export bypassed the held decoder")
		case <-time.After(5 * time.Second):
			t.Fatal("export did not reach decoder")
		}
		return done
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	first := start(ctx)
	second := start(t.Context())
	cancel()
	select {
	case r := <-first:
		if len(r.data) != 0 || !errors.Is(r.err, context.Canceled) || !errors.Is(r.err, picture.ErrBusy) {
			t.Fatalf("waiting export returned %d bytes, %v", len(r.data), r.err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("canceled export still waiting")
	}
	release()
	if r := <-second; r.err != nil || !bytes.HasPrefix(r.data, []byte("%PDF-")) {
		t.Fatalf("second export failed: %v", r.err)
	}
}
