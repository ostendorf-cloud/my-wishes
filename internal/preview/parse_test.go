// SPDX-License-Identifier: Apache-2.0

package preview

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func ptr[T any](v T) *T { return &v }

func TestParse(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		file     string
		base     string
		variant  string
		title    string
		shop     string
		cents    *int64
		currency *string
		image    string
	}{
		{
			name: "json-ld product wins over open graph", file: "jsonld-product.html", base: "https://www.example.com/p/1",
			title: "Espresso machine", shop: "Example Shop", cents: ptr(int64(12990)), currency: ptr("EUR"),
			image: "https://shop.example/img/a.png",
		},
		{
			name: "json-ld product inside a graph", file: "jsonld-graph.html", base: "https://www.graph.example/p/1",
			title: "Graph product", shop: "graph.example", cents: ptr(int64(129950)), currency: ptr("USD"),
			image: "https://www.graph.example/media/p.jpg",
		},
		{
			name: "open graph only", file: "opengraph.html", base: "https://shop.example/p",
			title: "Open Graph title", shop: "OG Shop", cents: ptr(int64(129900)), currency: ptr("CHF"),
			image: "https://shop.example/og.png",
		},
		{name: "title only", file: "title-only.html", base: "https://shop.example/p", title: "Only a title", shop: "shop.example"},
		{
			name: "iso-8859-1 page and comma price", file: "latin1.html", base: "https://shop.example/p",
			title: "Grüße aus Köln", shop: "shop.example", cents: ptr(int64(12990)), currency: ptr("EUR"),
		},
		{name: "unreadable price", file: "bad-price.html", base: "https://shop.example/p", title: "Bad price", shop: "shop.example"},
		{
			name: "relative open graph image", file: "relative-image.html", base: "https://shop.example/a/b/page",
			title: "Relative", shop: "shop.example", image: "https://shop.example/a/img/cover.webp",
		},
		{name: "no data at all", file: "nothing.html", base: "https://www.shop.example/p", shop: "shop.example"},
		{
			name: "elements of a page without structured data", file: "elements.html", base: "https://www.shop.example/p",
			title: "Desk lamp & shade", shop: "shop.example", cents: ptr(int64(7800)), currency: ptr("EUR"),
			image: "https://shop.example/large.jpg",
		},
		{
			name: "a price of another product is not taken", file: "elements-no-price.html", base: "https://www.shop.example/p",
			title: "Desk lamp", shop: "shop.example", image: "https://www.shop.example/small.jpg",
		},
		{
			name: "shopify variant from var meta", file: "shopify-meta.html", base: "https://shop.example/p", variant: "22",
			title: "Shirt - Blue / L", shop: "Example Shop", cents: ptr(int64(2499)), currency: ptr("EUR"),
			image: "https://shop.example/shirt.jpg",
		},
		{
			name: "shopify variant from the product json", file: "shopify-inline.html", base: "https://shop.example/p", variant: "22",
			title: "Shirt - Blue / L", shop: "shop.example", cents: ptr(int64(2499)), currency: ptr("EUR"),
			image: "https://cdn.shop.example/shirt-blue.jpg",
		},
		{
			name: "shopify variant without a picture", file: "shopify-inline.html", base: "https://shop.example/p", variant: "33",
			title: "Shirt - Red / L", shop: "shop.example", cents: ptr(int64(1999)), currency: ptr("EUR"),
			image: "https://shop.example/shirt.jpg",
		},
		{
			name: "variant the page does not name", file: "shopify-meta.html", base: "https://shop.example/p", variant: "99",
			title: "Shirt", shop: "Example Shop", cents: ptr(int64(1999)), currency: ptr("EUR"),
			image: "https://shop.example/shirt.jpg",
		},
		{
			name: "link without a variant", file: "shopify-meta.html", base: "https://shop.example/p",
			title: "Shirt", shop: "Example Shop", cents: ptr(int64(1999)), currency: ptr("EUR"),
			image: "https://shop.example/shirt.jpg",
		},
		{
			name: "page that mentions a captcha", file: "captcha-word.html", base: "https://shop.example/p",
			title: "Kettle", shop: "shop.example",
		},
		{
			name: "thomann page", file: "thomann-product.html", base: "https://www.thomann.de/de/x.htm",
			title: "📢 Waves eMotion LV1 Full Access Bundle", shop: "Musikhaus Thomann",
			image: "https://www.thomann.de/thumb/opengraph/pics/prod/656585.jpg",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			body, err := os.ReadFile(filepath.Join("testdata", tt.file))
			if err != nil {
				t.Fatal(err)
			}
			base, err := url.Parse(tt.base)
			if err != nil {
				t.Fatal(err)
			}
			got := parse(body, "text/html", base, tt.variant)
			if got.robotCheck {
				t.Error("taken for a robot check")
			}
			if got.title != tt.title || got.shop != tt.shop || got.imageURL != tt.image {
				t.Errorf("parse = title %q shop %q image %q, want %q %q %q", got.title, got.shop, got.imageURL, tt.title, tt.shop, tt.image)
			}
			if !equalPtr(got.priceCents, tt.cents) || !equalPtr(got.currency, tt.currency) {
				t.Errorf("price = %v %v, want %v %v", deref(got.priceCents), deref(got.currency), deref(tt.cents), deref(tt.currency))
			}
		})
	}
}

func equalPtr[T comparable](a, b *T) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func deref[T any](p *T) any {
	if p == nil {
		return nil
	}
	return *p
}

func TestParseCurrency(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, amount, code string
		numeric            bool
		cents              *int64
		currency           *string
	}{
		{"valid", "10,00", "EUR", false, ptr(int64(1000)), ptr("EUR")},
		{"lower case code is lifted", "10", "eur", false, ptr(int64(1000)), ptr("EUR")},
		{"code of four letters", "10", "EURO", false, nil, nil},
		{"code with a digit", "10", "E1R", false, nil, nil},
		{"no code and no symbol", "10", "", false, nil, nil},
		{"symbol stands in for the code", "10 €", "", false, ptr(int64(1000)), ptr("EUR")},
		{"json number", "1299.5", "USD", true, ptr(int64(129950)), ptr("USD")},
		{"no price", "free", "EUR", false, nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			cents, cur := price(tt.amount, tt.code, tt.numeric)
			if !equalPtr(cents, tt.cents) || !equalPtr(cur, tt.currency) {
				t.Errorf("price = %v %v, want %v %v", deref(cents), deref(cur), deref(tt.cents), deref(tt.currency))
			}
		})
	}
}

func TestParseLimits(t *testing.T) {
	t.Parallel()
	long := strings.Repeat("ä", 500)
	// The two differ: a title that is only the name of the shop is no title.
	body := `<html><head><title>` + long + `</title><meta property="og:site_name" content="` + strings.Repeat("ö", 500) + `"></head></html>`
	got := parse([]byte(body), "text/html; charset=utf-8", nil, "")
	if n := len([]rune(got.title)); n != maxTitleRunes {
		t.Errorf("title has %d runes, want %d", n, maxTitleRunes)
	}
	if n := len([]rune(got.shop)); n != maxShopRunes {
		t.Errorf("shop has %d runes, want %d", n, maxShopRunes)
	}
}

// The work of cutting the shop off a long title must not grow with the square of the page size. The
// letters differ in case outside of ASCII, where a comparison is slowest.
func TestParseLongShopName(t *testing.T) {
	t.Parallel()
	const size = maxTokenBytes - 1<<10
	title := "Lamp" + strings.Repeat(" - É", size/len(" - É"))
	site := strings.Repeat("é - ", size/2/len("é - "))
	body := `<html><head><meta property="og:site_name" content="` + site + `">` +
		`<meta name="title" content="` + title + `"><title>` + title + `</title></head></html>`
	got := parse([]byte(body), "text/html; charset=utf-8", nil, "")
	if want := string([]rune(title)[:maxTitleRunes]); got.title != want {
		t.Errorf("title = %q, want %q", got.title, want)
	}
	if want := string([]rune(site)[:maxShopRunes]); got.shop != want {
		t.Errorf("shop = %q, want %q", got.shop, want)
	}
}

func TestScanBoundsKeptValues(t *testing.T) {
	t.Parallel()
	// The limit falls into the second byte of an "é", which is left out as a whole.
	long := "a" + strings.Repeat("é", maxElementBytes)
	want := "a" + strings.Repeat("é", (maxElementBytes-1)/len("é"))
	body := `<meta property="og:title" content="` + long + `"><meta name="title" content="` + long + `">` +
		`<title>` + long + `</title><img id="landingImage" data-old-hires="` + long + `" src="` + long + `">` +
		`<script>{"id":1,"name":"` + long + `","featured_image":{"src":"` + long + `"}}</script>`
	got := scan(strings.NewReader(body), "1")
	for name, value := range map[string]string{
		"og:title": got.props["og:title"], "meta title": got.props["title"], "title": got.title,
		"data-old-hires": got.landingHires, "src": got.landingSrc,
		"variant name": got.variant.name, "variant image": got.variant.image,
	} {
		if value != want {
			t.Errorf("%s holds %d bytes, want %d", name, len(value), len(want))
		}
	}
}

func TestScanBoundsPriceClasses(t *testing.T) {
	page := `<div id="corePrice"><span class="` + strings.Repeat("a ", maxElementBytes) +
		`a-offscreen">1,00 €</span><span class="a-offscreen">2,00 €</span></div>`

	if got := scan(strings.NewReader(page), "").corePrice; got != "2,00 €" {
		t.Errorf("corePrice = %q, want the one whose class names it within the bound", got)
	}
}

func TestParseTitleEnding(t *testing.T) {
	t.Parallel()
	tests := []struct{ name, head, want string }{
		{"host and more behind it", `<title>Lamp : Shop.example: Home &amp; Garden</title>`, "Lamp"},
		{"site name", `<meta property="og:site_name" content="Lamp World"><title>Lamp - Lamp World</title>`, "Lamp"},
		{"last separator that the shop follows", `<title>Lamp | 2 pieces – shop.example</title>`, "Lamp | 2 pieces"},
		{"meta title comes first", `<meta name="title" content="Lamp · shop.example"><title>Other</title>`, "Lamp"},
		{"empty meta title", `<meta name="title" content=""><title>Lamp — shop.example</title>`, "Lamp"},
		{"only the host", `<title>Shop.Example</title>`, ""},
		{"only the site name", `<meta property="og:site_name" content="Lamp World"><title>lamp world</title>`, ""},
		{"separator that the shop does not follow", `<title>Lamp - 40 cm</title>`, "Lamp - 40 cm"},
		{"longer word than the site name", `<meta property="og:site_name" content="Shop"><title>Lamp - Shopping bag</title>`, "Lamp - Shopping bag"},
		{"open graph title stays whole", `<meta property="og:title" content="Lamp | shop.example">`, "Lamp | shop.example"},
		{"product title wins over the document title", `<span id="productTitle">Lamp</span><title>Other</title>`, "Lamp"},
		{"title inside inline svg after an empty style", `<svg><style/></svg><title>Lamp</title>`, "Lamp"},
		{"self-closing meta after an svg that is not closed", `<svg><meta property="og:title" content="Lamp" />`, "Lamp"},
	}
	base := &url.URL{Scheme: "https", Host: "www.shop.example", Path: "/p"}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := parse([]byte(tt.head), "text/html; charset=utf-8", base, ""); got.title != tt.want {
				t.Errorf("title = %q, want %q", got.title, tt.want)
			}
		})
	}
}

func TestParseRobotCheck(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, body string
		want       bool
	}{
		{"captcha form", `<title>Shop</title><form method="get" action="/errors/validateCaptcha"></form>`, true},
		{"title of a check", `<title>just a moment...</title>`, true},
		{"denied", `<title>Access Denied</title>`, true},
		{"title that only contains the words", `<title>Access Denied, a novel</title>`, false},
		{"product with such a name", `<title>Robot Check</title><meta property="og:title" content="Robot Check">`, false},
		{"structured data", `<title>Bot Check</title><script type="application/ld+json">{"@type":"Product","name":"Bot Check"}</script>`, false},
		{"product title element", `<title>Robot Check</title><span id="productTitle">Robot Check</span>`, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := parse([]byte(tt.body), "text/html", nil, ""); got.robotCheck != tt.want {
				t.Errorf("robotCheck = %v, want %v", got.robotCheck, tt.want)
			}
		})
	}
}

func TestParseVariantValues(t *testing.T) {
	t.Parallel()
	const head = `<title>Shirt</title><meta property="og:price:amount" content="19.99">`
	const currency = `<meta property="og:price:currency" content="EUR">`
	tests := []struct {
		name, page string
		title      string
		cents      *int64
	}{
		{"a price as text is ignored", currency + `<script>[{"id":5,"price":"24.99","name":"Shirt - L"}]</script>`, "Shirt - L", ptr(int64(1999))},
		{"a decimal price is ignored", currency + `<script>[{"id":5,"price":24.99}]</script>`, "Shirt", ptr(int64(1999))},
		{"an object that does not decode is skipped", currency + `<script>a={"id":5,oops};b={"id":5,"price":2499}</script>`, "Shirt", ptr(int64(2499))},
		{"each value from the first object that has it", currency + `<script>[{"id":5,"price":2499}]</script><script>[{"id":5,"price":2999,"name":"Shirt - L"}]</script>`, "Shirt - L", ptr(int64(2499))},
		{"another ID with the same start", currency + `<script>[{"id":55,"price":2499}]</script>`, "Shirt", ptr(int64(1999))},
		{"without a currency the price of the page stays", `<script>[{"id":5,"price":2499}]</script>`, "Shirt", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := parse([]byte(head+tt.page), "text/html", nil, "5")
			if got.title != tt.title || !equalPtr(got.priceCents, tt.cents) {
				t.Errorf("parse = %q %v, want %q %v", got.title, deref(got.priceCents), tt.title, deref(tt.cents))
			}
		})
	}
}

// A token over the limit of the tokenizer ends the scan, and what came before it counts.
func TestParseKeepsWhatCameBeforeAHugeToken(t *testing.T) {
	t.Parallel()
	body := `<title>Lamp</title><meta name="x" content="` + strings.Repeat("a", maxTokenBytes) + `">` +
		`<meta property="og:image" content="/late.png">`
	got := parse([]byte(body), "text/html; charset=utf-8", &url.URL{Scheme: "https", Host: "shop.example"}, "")
	if got.title != "Lamp" || got.imageURL != "" {
		t.Errorf("parse = %q %q", got.title, got.imageURL)
	}
}

func TestVariantID(t *testing.T) {
	t.Parallel()
	tests := []struct{ final, link, want string }{
		{"https://shop.example/p?variant=1", "https://shop.example/p?variant=2", "1"},
		{"https://shop.example/p", "https://shop.example/p?variant=2", "2"},
		{"https://shop.example/p?variant=abc", "https://shop.example/p", ""},
		{"https://shop.example/p?variant=123456789012345678901", "https://shop.example/p", ""},
		{"https://shop.example/p", "https://shop.example/p", ""},
	}
	for _, tt := range tests {
		final, err := url.Parse(tt.final)
		if err != nil {
			t.Fatal(err)
		}
		link, err := url.Parse(tt.link)
		if err != nil {
			t.Fatal(err)
		}
		if got := variantID(final, link); got != tt.want {
			t.Errorf("variantID(%s, %s) = %q, want %q", tt.final, tt.link, got, tt.want)
		}
	}
}
