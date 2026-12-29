// SPDX-License-Identifier: Apache-2.0

package listpdf

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"strings"
	"testing"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
	"golang.org/x/image/draw"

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
