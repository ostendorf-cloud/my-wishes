// SPDX-License-Identifier: Apache-2.0

package preview

import (
	"bytes"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/html/charset"
)

const (
	maxTitleRunes = 200
	maxShopRunes  = 200
	// maxJSONLDBytes bounds one structured data block. A shop that puts its catalog into one
	// block is not worth the memory.
	maxJSONLDBytes = 256 << 10
)

var currencyCode = regexp.MustCompile(`^[A-Z]{3}$`)

// parsed is what a page says about a product. The picture address is absolute but not yet checked.
type parsed struct {
	title      string
	shop       string
	priceCents *int64
	currency   *string
	imageURL   string
	// robotCheck is true when the page asks to prove that a person reads it.
	robotCheck bool
}

// robotTitles are the document titles of check pages that answer with status 200.
var robotTitles = []string{
	"Robot Check", "Bot Check", "Just a moment...", "Access Denied",
	"Attention Required! | Cloudflare", "Pardon Our Interruption",
}

// parse reads the product from an HTML document. The body is decoded from the charset of the
// header or the document to UTF-8. base is the final address of the page, and variant the ID of the
// variant that the link names, or empty. A value of the variant wins over structured data, which
// wins over Open Graph and product meta tags, which win over the elements of the page and the
// document title.
func parse(body []byte, contentType string, base *url.URL, variant string) parsed {
	r, err := charset.NewReader(bytes.NewReader(body), contentType)
	if err != nil {
		return parsed{}
	}
	found := scan(r, variant)
	product, hasProduct := productFromJSONLD(found.jsonld)

	host := ""
	if base != nil {
		host = shopOfHost(base)
	}
	// Cut before the titles are compared with it, so that the work grows with their length alone.
	site := truncate(clean(found.props["og:site_name"]), maxShopRunes)
	out := parsed{
		title: truncate(firstNonEmpty(
			clean(found.variant.name),
			clean(product.name),
			clean(found.props["og:title"]),
			clean(found.productTitle),
			withoutShop(clean(found.props["title"]), site, host),
			withoutShop(clean(found.title), site, host),
		), maxTitleRunes),
		shop: firstNonEmpty(site, host),
	}
	out.robotCheck = !hasProduct && clean(found.props["og:title"]) == "" && clean(found.productTitle) == "" &&
		(found.captchaForm || slices.ContainsFunc(robotTitles, func(t string) bool {
			return strings.EqualFold(t, clean(found.title))
		}))

	out.priceCents, out.currency = productPrice(found, product)

	image := ""
	if len(product.images) > 0 {
		image = product.images[0]
	}
	image = strings.TrimSpace(firstNonEmpty(
		found.variant.image, image, found.props["og:image"], found.props["og:image:secure_url"],
		found.landingHires, found.landingSrc,
	))
	if image != "" && base != nil {
		if ref, err := url.Parse(image); err == nil {
			out.imageURL = base.ResolveReference(ref).String()
		}
	}
	return out
}

// productPrice picks the amount of the variant, else of the structured data, the meta tags or the
// price element. The amount of a variant has no currency of its own, so it counts only when the page
// names one.
func productPrice(found found, product product) (*int64, *string) {
	var amount, code string
	var numeric bool
	if len(product.offers) > 0 {
		o := product.offers[0]
		amount, code, numeric = o.amount, o.currency, o.numeric
	}
	if amount == "" {
		amount = firstNonEmpty(found.props["product:price:amount"], found.props["og:price:amount"])
		code = firstNonEmpty(found.props["product:price:currency"], found.props["og:price:currency"])
	}
	if amount == "" {
		amount = found.corePrice
	}
	if found.variant.cents != nil {
		_, symbol, _ := parsePrice(amount)
		currency := normalizeCurrency(firstNonEmpty(
			code, symbol, found.props["product:price:currency"], found.props["og:price:currency"],
		))
		if currency != "" {
			return found.variant.cents, &currency
		}
	}
	return price(amount, code, numeric)
}

// withoutShop cuts the ending that names the shop off a document title, such as "Lamp | Shop". It
// cuts at the last separator that the site name or the host follows. A title that is only the name
// of the shop is no title.
func withoutShop(title, site, host string) string {
	var names []string
	for _, name := range []string{site, host} {
		if name != "" {
			names = append(names, name)
		}
	}
	cut := -1
	for _, name := range names {
		if strings.EqualFold(title, name) {
			return ""
		}
		for _, separator := range []string{" | ", " - ", " – ", " — ", " : ", " · "} {
			for i := 0; ; {
				at := strings.Index(title[i:], separator)
				if at < 0 {
					break
				}
				at += i
				if startsWithName(title[at+len(separator):], name) {
					cut = max(cut, at)
				}
				i = at + 1
			}
		}
	}
	if cut < 0 {
		return title
	}
	return title[:cut]
}

// startsWithName reports whether s begins with name as a whole word, ignoring case.
func startsWithName(s, name string) bool {
	if len(s) < len(name) || !strings.EqualFold(s[:len(name)], name) {
		return false
	}
	next, _ := utf8.DecodeRuneInString(s[len(name):])
	return !unicode.IsLetter(next) && !unicode.IsDigit(next)
}

// shopOfHost is the host of an address without "www.".
func shopOfHost(u *url.URL) string {
	return truncate(strings.TrimPrefix(strings.ToLower(u.Hostname()), "www."), maxShopRunes)
}

// price turns the texts of a page into cents and a currency. Both are nil when the amount cannot be
// read. The currency is nil when it is not three upper case letters.
func price(amount, code string, numeric bool) (*int64, *string) {
	var cents int64
	var ok bool
	var symbol string
	if numeric {
		cents, ok = parseJSONNumber(amount)
	} else {
		cents, symbol, ok = parsePrice(amount)
	}
	if !ok {
		return nil, nil
	}
	code = strings.ToUpper(strings.TrimSpace(code))
	if code == "" {
		code = symbol
	}
	if !currencyCode.MatchString(code) {
		return nil, nil
	}
	return &cents, &code
}

// clean trims a text and collapses every run of white space into one space.
func clean(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func truncate(s string, maxRunes int) string { //nolint:unparam // The title and the shop have limits of their own.
	if utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	return string([]rune(s)[:maxRunes])
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
