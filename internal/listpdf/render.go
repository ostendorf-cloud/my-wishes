// SPDX-License-Identifier: Apache-2.0

package listpdf

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/signintech/gopdf"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/ostendorf-cloud/my-wishes/internal/picture"
)

// List contains only printable fields and active wishes in saved order.
type List struct {
	Title, Occasion, Greeting string
	Date                      time.Time
	Wishes                    []Wish
}

// Wish loads its stored picture on demand so the renderer can discard the original after sizing it.
type Wish struct {
	Title, Shop, URL, Note, Currency string
	Price                            *int64
	Priority                         int
	Picture                          func(context.Context) []byte
}

// ErrGlyph prevents silent substitution of spaces for missing characters.
var ErrGlyph = errors.New("the PDF font cannot display all characters")

// ErrLimit means that a complete document cannot fit the print or memory budget.
var ErrLimit = errors.New("list exceeds PDF limits")

const (
	maxBytes = 8 << 20
	margin   = 32
)

type document struct {
	gopdf.GoPdf
	width, bottom, y float64
	german           bool
	remaining        int
	layoutBudget     int
}

// Render accepts the optional guest destination separately so it never enters the list model.
func Render(ctx context.Context, list List, locale, shareURL string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	paper := gopdf.Rect{W: 612, H: 792}
	if locale == "de-DE" {
		paper = gopdf.Rect{W: 595.28, H: 841.89}
	}
	d := document{width: paper.W - 2*margin, bottom: paper.H - margin, german: locale == "de-DE", remaining: maxBytes, layoutBudget: 32 << 20}
	d.Start(gopdf.Config{PageSize: paper})
	if err := d.AddTTFFontData("Go", goregular.TTF); err != nil {
		return nil, fmt.Errorf("embed font: %w", err)
	}
	if err := d.SetFont("Go", "", 12); err != nil {
		return nil, err
	}
	if err := d.page(); err != nil {
		return nil, err
	}
	meta := list.Occasion
	if !list.Date.IsZero() {
		layout := "January 2, 2006"
		if d.german {
			layout = "02.01.2006"
		}
		meta = join(meta, list.Date.Format(layout))
	}
	if err := d.block(ctx, list.Title, meta, list.Greeting, "", nil, shareURL, true); err != nil {
		return nil, err
	}
	for _, w := range list.Wishes {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		link := ""
		if u, err := url.Parse(w.URL); err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != "" && u.User == nil && !strings.ContainsAny(w.URL, " \t\r\n\\") {
			link = w.URL
		}
		if err := d.block(ctx, w.Title, d.details(w), w.Note, link, w.Picture, "", false); err != nil {
			return nil, err
		}
	}
	out := output{ctx: ctx}
	if _, err := d.WriteTo(&out); err != nil {
		return nil, err
	}
	if out.err != nil {
		return nil, out.err
	}
	return out.buf.Bytes(), nil
}

// gopdf ignores some writer errors. Remember the first and discard subsequent writes.
type output struct {
	ctx context.Context
	buf bytes.Buffer
	err error
}

func (o *output) Write(p []byte) (int, error) {
	if o.err == nil {
		o.err = o.ctx.Err()
	}
	if o.err == nil && len(p) > maxBytes-o.buf.Len() {
		o.err = ErrLimit
	}
	if o.err != nil {
		return 0, o.err
	}
	return o.buf.Write(p)
}

func join(a, b string) string {
	if a == "" {
		return b
	}
	if b == "" {
		return a
	}
	return a + " · " + b
}

func (d *document) label(en, de string) string {
	if d.german {
		return de
	}
	return en
}

func (d *document) details(w Wish) string {
	meta := w.Shop
	if w.Price != nil {
		p := *w.Price
		amount := fmt.Sprintf("%d%s%02d", p/100, d.label(".", ","), p%100)
		currency := w.Currency
		if currency == "EUR" {
			currency = "€"
		}
		if !d.german && currency == "€" {
			amount = currency + amount
		} else {
			amount += " " + currency
		}
		meta = join(meta, amount)
	}
	switch w.Priority {
	case 0:
		meta = join(meta, d.label("Idea", "Idee"))
	case 2:
		meta = join(meta, d.label("Most wanted", "Herzenswunsch"))
	}
	return meta
}

const top = 62

func (d *document) page() error {
	d.AddPage()
	d.SetFillColor(160, 43, 130)
	d.RectFromUpperLeftWithStyle(32, 32, 18, 3, "F")
	d.RectFromUpperLeftWithStyle(33.5, 36, 15, 7, "F")
	for _, sign := range []float64{-1, 1} {
		d.Curve(41, 32, 41+sign*10, 32, 41+sign*3, 21, 41, 32, "F")
	}
	d.y = top
	return d.line("My Wishes", 58, 42, 14, true)
}

func (d *document) line(text string, x, y, size float64, accent bool) error {
	if err := d.SetFontSize(size); err != nil {
		return err
	}
	d.SetTextColor(42, 36, 52)
	if accent {
		d.SetTextColor(160, 43, 130)
	}
	d.SetXY(x, y)
	return d.Text(text)
}

type (
	row struct {
		text         string
		size         float64
		link, accent bool
	}
	layout struct {
		rows   []row
		height float64
		fullAt int
	}
)

func decodeThumbnail(ctx context.Context, data []byte, decode func([]byte) graphic) (graphic, error) {
	release, err := picture.AcquireDecodeTurn(ctx)
	if err != nil {
		return graphic{}, err
	}
	defer release()
	return decode(data), nil
}

func (d *document) block(ctx context.Context, title, meta, note, link string, load func(context.Context) []byte, share string, heading bool) error {
	var photo, code graphic
	if load != nil {
		data := load(ctx)
		if err := ctx.Err(); err != nil {
			return err
		}
		if len(data) > 0 {
			var err error
			photo, err = decodeThumbnail(ctx, data, thumbnail)
			if err != nil {
				return err
			}
			if err := ctx.Err(); err != nil {
				return err
			}
		}
	}
	caption := ""
	if share != "" {
		code = qrImage(share)
		if code.data == nil {
			return ErrLimit
		}
		caption = d.label("Guest link", "Gästelink")
	} else if link != "" && len(link) <= 180 {
		code = qrImage(link)
	}
	address := ""
	if link != "" && code.data == nil {
		address = link
	}
	// Bound retained images and text before gopdf builds the final streams.
	d.remaining -= len(photo.data) + len(code.data) + len(title) + len(meta) + len(note) + len(link)
	if d.remaining < 0 {
		return ErrLimit
	}
	left, right := 0., 0.
	if photo.data != nil {
		left = 76
	}
	if code.data != nil {
		right = 84
	}
	var l layout
	for _, size := range []float64{11, 10, 9, 8, 7, 6} {
		l = layout{fullAt: -1}
		width := d.width - left - right
		titleSize := size + 3
		if heading {
			titleSize += 6
		}
		for i, r := range []row{
			{text: title, size: titleSize, link: link != "", accent: heading || link != ""},
			{text: meta, size: size},
			{text: note, size: size},
			{text: address, size: size, link: true, accent: true},
		} {
			if i == 2 && size < 11 {
				width = d.width
				l.height = max(l.height, left, right)
				l.fullAt = len(l.rows)
			}
			if err := d.wrap(&l, r, width); err != nil {
				return err
			}
		}
		l.height = max(l.height, left, right)
		if l.height <= d.bottom-top {
			break
		}
	}
	if l.height > d.bottom-top {
		return ErrLimit
	}
	// gopdf keeps drawing commands until WriteTo. Budget 2 KiB per wrapped
	// row, 4 KiB for block and page furniture, and copies of image streams.
	// The source and repeated annotation bytes have a separate 8 MiB cap.
	d.layoutBudget -= 4096 + 2048*len(l.rows) + 3*(len(photo.data)+len(code.data))
	if d.layoutBudget < 0 {
		return ErrLimit
	}
	if d.y+l.height > d.bottom {
		if err := d.page(); err != nil {
			return err
		}
	}
	if err := d.place(photo, margin, d.y, 64); err != nil {
		return err
	}
	if err := d.place(code, margin+d.width-72, d.y, 72); err != nil {
		return err
	}
	if caption != "" {
		if err := d.line(caption, margin+d.width-60, d.y+81, 10, true); err != nil {
			return err
		}
	}
	y := d.y
	for i, r := range l.rows {
		if err := ctx.Err(); err != nil {
			return err
		}
		x := margin + left
		if l.fullAt >= 0 && i >= l.fullAt {
			y = max(y, d.y+max(left, right))
			x = margin
		}
		if r.link {
			d.remaining -= len(link)
			if d.remaining < 0 {
				return ErrLimit
			}
			w, err := d.measureAt(r.text, r.size)
			if err != nil {
				return err
			}
			d.AddExternalLink(link, x, y, w, r.size+2)
		}
		if err := d.line(r.text, x, y+r.size, r.size, r.accent); err != nil {
			return err
		}
		y += r.size * 1.25
	}
	d.y += l.height + 10
	d.SetFillColor(243, 239, 244)
	d.RectFromUpperLeftWithStyle(margin, d.y, d.width, 1, "F")
	d.y += 10
	return nil
}

func (d *document) measureAt(s string, size float64) (float64, error) {
	if err := d.SetFontSize(size); err != nil {
		return 0, err
	}
	return d.MeasureTextWidth(s)
}

func (d *document) wrap(l *layout, r row, width float64) error {
	text := []rune(strings.Join(strings.Fields(r.text), " "))
	if len(text) == 0 {
		return nil
	}
	if err := d.SetFontSize(r.size); err != nil {
		return err
	}
	widths := map[rune]float64{}
	for len(text) > 0 {
		total := 0.
		end, space := 0, 0
		for _, c := range text {
			w, ok := widths[c]
			if !ok {
				present, err := d.IsCurrFontContainGlyph(c)
				if err != nil {
					return err
				}
				if !present {
					return ErrGlyph
				}
				w, err = d.MeasureTextWidth(string(c))
				if err != nil {
					return err
				}
				widths[c] = w
			}
			if total+w > width {
				break
			}
			total += w
			end++
			if c == ' ' {
				space = end
			}
		}
		if end < len(text) && space > end/2 {
			end = space
		}
		if end == 0 {
			return ErrLimit
		}
		r.text = strings.TrimSpace(string(text[:end]))
		l.rows = append(l.rows, r)
		l.height += r.size * 1.25
		text = text[end:]
	}
	return nil
}
