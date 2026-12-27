// SPDX-License-Identifier: Apache-2.0

// Package preview makes the outbound requests of the server: it reads what a shop page publishes
// about a product, so that a link fills a wish, and it downloads the file of a picture link.
// A link comes from a signed in owner but points anywhere, which makes the fetch a server side
// request forgery tool. Three things hold it in check: the dialer refuses every address that is not
// a public unicast address at the moment of the connection (guard.go, client.go), the fetch is
// bounded in redirects, time and size (client.go), and what comes back is untrusted: the page is read
// as text (parse.go), and the caller of FetchPicture checks the bytes.
package preview

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	_ "image/gif"  // Registers the decoder that image.DecodeConfig uses.
	_ "image/jpeg" // Registers the decoder that image.DecodeConfig uses.
	_ "image/png"  // Registers the decoder that image.DecodeConfig uses.
	"net/http"
	"net/url"

	_ "golang.org/x/image/webp" // Registers the decoder that image.DecodeConfig uses.
)

const (
	maxImageSide = 8000
	// acceptImages is the Accept header of a request for a picture.
	acceptImages = "image/jpeg,image/png,image/webp,image/gif"
)

var (
	pageTypes  = []string{"text/html", "application/xhtml+xml"}
	imageTypes = []string{"image/jpeg", "image/png", "image/webp", "image/gif"}
	// formatTypes maps the format name of the image package to the media type that is stored.
	formatTypes = map[string]string{"jpeg": "image/jpeg", "png": "image/png", "webp": "image/webp", "gif": "image/gif"}
)

// Image is a picture that passed every check.
type Image struct {
	ContentType string
	Data        []byte
}

// Result is what a page says about a product.
type Result struct {
	// Unreadable is true when the shop refused the server or its page names no product. URL is then
	// the link of the request, Shop its host and Title comes from the path, if it holds words.
	Unreadable bool
	// URL is the final address of the page, after the redirects.
	URL        string
	Title      string
	Shop       string
	PriceCents *int64
	Currency   *string
	// Image is nil when the page names no picture or the picture failed a check.
	Image *Image
}

// Fetch gets the page at rawURL, reads the product from it and downloads its picture. A picture
// that cannot be fetched does not fail the preview, and neither does a shop that refuses: the result
// is then Unreadable. At most four calls work at once, the others wait within their timeout.
func (c *Client) Fetch(ctx context.Context, rawURL string) (Result, error) {
	u, err := c.checkURL(rawURL)
	if err != nil {
		return Result{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	select {
	case c.slots <- struct{}{}:
		defer func() { <-c.slots }()
	case <-ctx.Done():
		return Result{}, fmt.Errorf("%w: waiting for a free slot: %w", ErrFetch, ctx.Err())
	}

	page, err := c.get(ctx, u, "text/html,application/xhtml+xml", acceptLanguage(ctx), c.maxPage, cutOverLimit, pageTypes...)
	if errors.Is(err, errRefused) {
		return unreadable(rawURL, u, page.url), nil
	}
	if err != nil {
		return Result{}, err
	}
	p := parse(page.body, page.contentType, page.url, variantID(page.url, u))
	if p.robotCheck || (p.title == "" && p.priceCents == nil && p.imageURL == "") {
		return unreadable(rawURL, u, page.url), nil
	}
	res := Result{URL: page.url.String(), Title: p.title, Shop: p.shop, PriceCents: p.priceCents, Currency: p.currency}
	if p.imageURL != "" {
		if img, err := c.fetchImage(ctx, p.imageURL); err == nil {
			res.Image = &img
		}
	}
	return res, nil
}

// unreadable is the result for a shop whose page tells nothing. The address after the redirects can
// be a check page, so the result keeps the link of the request.
func unreadable(rawURL string, link, final *url.URL) Result {
	title := titleFromAddress(link)
	if title == "" {
		title = titleFromAddress(final)
	}
	return Result{Unreadable: true, URL: rawURL, Title: title, Shop: shopOfHost(link)}
}

func (c *Client) fetchImage(ctx context.Context, raw string) (Image, error) {
	u, err := c.checkURL(raw)
	if err != nil {
		return Image{}, err
	}
	r, err := c.get(ctx, u, acceptImages, "", c.maxImage, refuseOverLimit, imageTypes...)
	if err != nil {
		return Image{}, err
	}
	sniffed := http.DetectContentType(r.body)
	if sniffed != r.mediaType {
		return Image{}, fmt.Errorf("%w: header says %s, bytes say %s", ErrFetch, r.mediaType, sniffed)
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(r.body))
	if err != nil {
		return Image{}, fmt.Errorf("%w: %w", ErrFetch, err)
	}
	if formatTypes[format] != sniffed {
		return Image{}, fmt.Errorf("%w: format %s", ErrFetch, format)
	}
	if cfg.Width < 1 || cfg.Height < 1 || cfg.Width > maxImageSide || cfg.Height > maxImageSide {
		return Image{}, fmt.Errorf("%w: size %dx%d", ErrFetch, cfg.Width, cfg.Height)
	}
	return Image{ContentType: sniffed, Data: r.body}, nil
}
