// SPDX-License-Identifier: Apache-2.0

package preview

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// testClient reaches the httptest server: it listens on loopback and on a random port.
func testClient(o Options, srv *httptest.Server) *Client {
	o.Allow = func(netip.Addr) bool { return true }
	c := New(o)
	c.extraPort = portOf(srv)
	return c
}

func portOf(srv *httptest.Server) string {
	u, err := url.Parse(srv.URL)
	if err != nil {
		panic(err)
	}
	return u.Port()
}

func pngBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// A 1x1 lossless WebP.
var webpBytes = []byte{
	0x52, 0x49, 0x46, 0x46, 0x1a, 0x00, 0x00, 0x00, 0x57, 0x45, 0x42, 0x50, 0x56, 0x50, 0x38, 0x4c,
	0x0d, 0x00, 0x00, 0x00, 0x2f, 0x00, 0x00, 0x00, 0x10, 0x07, 0x10, 0x11, 0x11, 0x88, 0x88, 0xfe,
	0x07, 0x00,
}

func page(image string) string {
	return `<html><head><title>T</title><meta property="og:image" content="` + image + `"></head></html>`
}

func serve(t *testing.T, routes map[string]http.HandlerFunc) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	for p, h := range routes {
		mux.HandleFunc(p, h)
	}
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func body(contentType, data string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", contentType)
		_, _ = w.Write([]byte(data))
	}
}

func TestDefaultClientRefusesLoopback(t *testing.T) {
	t.Parallel()
	srv := serve(t, map[string]http.HandlerFunc{"/": body("text/html", "<title>x</title>")})
	c := New(Options{})
	c.extraPort = portOf(srv)
	for _, link := range []string{srv.URL, strings.Replace(srv.URL, "127.0.0.1", "localhost", 1), "http://[::1]/", "http://169.254.169.254/"} {
		_, err := c.Fetch(t.Context(), link)
		if !errors.Is(err, ErrFetch) {
			t.Errorf("Fetch(%s) = %v, want ErrFetch", link, err)
		}
	}
}

func TestFetchInvalidURL(t *testing.T) {
	t.Parallel()
	c := New(Options{})
	for _, link := range []string{
		"", "not a url", "ftp://example.com/", "file:///etc/passwd", "javascript:alert(1)", "//example.com/",
		"http://", "http://user:pw@example.com/", "http://example.com:8080/", "https://example.com:22/",
		"http://example.com/" + strings.Repeat("a", 2000),
	} {
		_, err := c.Fetch(t.Context(), link)
		if !errors.Is(err, ErrInvalidURL) {
			t.Errorf("Fetch(%q) = %v, want ErrInvalidURL", link, err)
		}
	}
}

func TestFetchOK(t *testing.T) {
	t.Parallel()
	var lang, agent string
	srv := serve(t, map[string]http.HandlerFunc{
		"/p": func(w http.ResponseWriter, r *http.Request) {
			lang, agent = r.Header.Get("Accept-Language"), r.Header.Get("User-Agent")
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<html><head><title>Lamp</title>
<meta property="og:image" content="/img.png"><meta property="og:price:amount" content="19,99"><meta property="og:price:currency" content="EUR">
</head></html>`))
		},
		"/img.png": func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(pngBytes(t, 4, 3))
		},
	})
	ctx := WithAcceptLanguage(t.Context(), "de-DE,de;q=0.9")
	got, err := testClient(Options{}, srv).Fetch(ctx, srv.URL+"/p")
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "Lamp" || got.URL != srv.URL+"/p" || got.PriceCents == nil || *got.PriceCents != 1999 || got.Currency == nil || *got.Currency != "EUR" {
		t.Errorf("result = %+v", got)
	}
	if got.Image == nil || got.Image.ContentType != "image/png" || len(got.Image.Data) == 0 {
		t.Errorf("image = %+v", got.Image)
	}
	if lang != "de-DE,de;q=0.9" || agent != "my-wishes-preview" {
		t.Errorf("headers: Accept-Language %q, User-Agent %q", lang, agent)
	}
}

func TestFetchRedirects(t *testing.T) {
	t.Parallel()
	hops := func(n int) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			var i int
			_, _ = fmt.Sscanf(r.URL.Path, "/hop/%d", &i)
			if i >= n {
				w.Header().Set("Content-Type", "text/html")
				_, _ = w.Write([]byte("<title>end</title>"))
				return
			}
			http.Redirect(w, r, fmt.Sprintf("/hop/%d", i+1), http.StatusFound)
		}
	}
	tests := []struct {
		name    string
		handler http.HandlerFunc
		path    string
		ok      bool
	}{
		{"five redirects pass", hops(5), "/hop/0", true},
		{"a sixth redirect is refused", hops(6), "/hop/0", false},
		{"a redirect to another scheme", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "ftp://example.com/", http.StatusFound)
		}, "/", false},
		{"a redirect to a bad port", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "http://example.com:8080/", http.StatusFound)
		}, "/", false},
		{"a redirect with credentials", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "http://u:p@example.com/", http.StatusFound)
		}, "/", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			srv := serve(t, map[string]http.HandlerFunc{"/": tt.handler})
			_, err := testClient(Options{}, srv).Fetch(t.Context(), srv.URL+tt.path)
			if tt.ok != (err == nil) {
				t.Errorf("err = %v, want ok %v", err, tt.ok)
			}
			if !tt.ok && (!errors.Is(err, ErrFetch) || errors.Is(err, ErrInvalidURL)) {
				t.Errorf("err = %v, want ErrFetch and not ErrInvalidURL", err)
			}
		})
	}
}

func TestFetchRedirectToAnotherAddressIsRefused(t *testing.T) {
	t.Parallel()
	var hit atomic.Bool
	target := serve(t, map[string]http.HandlerFunc{"/": func(w http.ResponseWriter, _ *http.Request) {
		hit.Store(true)
		w.Header().Set("Content-Type", "text/html")
	}})
	shop := serve(t, map[string]http.HandlerFunc{"/": func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusFound)
	}})
	// The guard lets the first connection through and refuses every later one, as it refuses the
	// address of a redirect that points at an internal host.
	var dials atomic.Int32
	c := New(Options{Allow: func(netip.Addr) bool { return dials.Add(1) == 1 }})
	c.extraPort = portOf(shop)
	_, err := c.Fetch(t.Context(), shop.URL)
	if !errors.Is(err, ErrFetch) {
		t.Errorf("err = %v, want ErrFetch", err)
	}
	if hit.Load() {
		t.Error("the redirect target was reached")
	}
}

func TestFetchLimits(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		opts    Options
		handler http.HandlerFunc
	}{
		{"wrong content type", Options{}, body("application/json", "{}")},
		{"no content type", Options{}, func(w http.ResponseWriter, _ *http.Request) { w.Header()["Content-Type"] = nil }},
		{"status 404", Options{}, func(w http.ResponseWriter, _ *http.Request) { http.NotFound(w, nil) }},
		{"status 500", Options{}, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(500) }},
		{"slow server", Options{Timeout: 100 * time.Millisecond}, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(200)
			w.(http.Flusher).Flush()
			select {
			case <-r.Context().Done():
			case <-time.After(3 * time.Second):
			}
		}},
		{"slow header", Options{HeaderTimeout: 100 * time.Millisecond}, func(_ http.ResponseWriter, r *http.Request) {
			select {
			case <-r.Context().Done():
			case <-time.After(3 * time.Second):
			}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			srv := serve(t, map[string]http.HandlerFunc{"/": tt.handler})
			_, err := testClient(tt.opts, srv).Fetch(t.Context(), srv.URL)
			if !errors.Is(err, ErrFetch) {
				t.Errorf("err = %v, want ErrFetch", err)
			}
		})
	}
}

func TestFetchPageAtTheLimit(t *testing.T) {
	t.Parallel()
	doc := "<title>ok</title>"
	srv := serve(t, map[string]http.HandlerFunc{"/": body("application/xhtml+xml", doc)})
	got, err := testClient(Options{MaxPage: int64(len(doc))}, srv).Fetch(t.Context(), srv.URL)
	if err != nil || got.Title != "ok" {
		t.Errorf("Fetch = %+v, %v", got, err)
	}
}

func TestFetchCutsALongPage(t *testing.T) {
	t.Parallel()
	head := `<title>Lamp</title>`
	doc := head + strings.Repeat(" ", 100) + `<meta property="og:image" content="/img.png">`
	srv := serve(t, map[string]http.HandlerFunc{
		"/":        body("text/html", doc),
		"/img.png": body("image/png", string(pngBytes(t, 2, 2))),
	})
	got, err := testClient(Options{MaxPage: int64(len(head) + 50)}, srv).Fetch(t.Context(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if got.Unreadable || got.Title != "Lamp" || got.Image != nil {
		t.Errorf("result = %+v, want the title before the cut and nothing behind it", got)
	}
}

func TestFetchRefused(t *testing.T) {
	t.Parallel()
	const refusing = `<title>Please verify you are human</title><meta property="og:title" content="Check">`
	answer := func(status int, header string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			if header != "" {
				w.Header().Set("cf-mitigated", header)
			}
			w.WriteHeader(status)
			_, _ = w.Write([]byte(refusing))
		}
	}
	tests := []struct {
		name    string
		handler http.HandlerFunc
	}{
		{"status 403", answer(http.StatusForbidden, "")},
		{"status 429", answer(http.StatusTooManyRequests, "")},
		{"status 503", answer(http.StatusServiceUnavailable, "")},
		{"challenge header", answer(http.StatusOK, "challenge")},
		{"robot check", body("text/html", `<title>Robot Check</title>`)},
		{"page that names nothing", body("text/html", `<html><body><div id="app"></div></body></html>`)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			srv := serve(t, map[string]http.HandlerFunc{"/": tt.handler})
			link := srv.URL + "/Blue-Desk-Lamp/dp/B000000000?ref=x"
			got, err := testClient(Options{}, srv).Fetch(t.Context(), link)
			if err != nil {
				t.Fatal(err)
			}
			want := Result{Unreadable: true, URL: link, Title: "Blue Desk Lamp", Shop: "127.0.0.1"}
			if got != want {
				t.Errorf("result = %+v, want %+v", got, want)
			}
		})
	}
}

// A short link holds no words, so the title comes from the address after the redirect. The link
// stays the one of the request.
func TestFetchRefusedBehindARedirect(t *testing.T) {
	t.Parallel()
	srv := serve(t, map[string]http.HandlerFunc{
		"/d/012AbCd": func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/Blue-Desk-Lamp/p1", http.StatusMovedPermanently)
		},
		"/Blue-Desk-Lamp/p1": func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusForbidden) },
	})
	got, err := testClient(Options{}, srv).Fetch(t.Context(), srv.URL+"/d/012AbCd")
	if err != nil {
		t.Fatal(err)
	}
	if !got.Unreadable || got.URL != srv.URL+"/d/012AbCd" || got.Title != "Blue Desk Lamp" {
		t.Errorf("result = %+v", got)
	}
}

func TestFetchVariantOfTheLink(t *testing.T) {
	t.Parallel()
	const product = `<title>Shirt</title><meta property="og:price:currency" content="EUR">
<script>var meta = {"product":{"variants":[{"id":7,"price":1999,"name":"Shirt - Blue"}]}};</script>`
	srv := serve(t, map[string]http.HandlerFunc{
		"/p":     body("text/html", product),
		"/short": func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/p", http.StatusFound) },
		"/long": func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/p?variant=7", http.StatusFound)
		},
	})
	for _, link := range []string{"/p?variant=7", "/short?variant=7", "/long"} {
		got, err := testClient(Options{}, srv).Fetch(t.Context(), srv.URL+link)
		if err != nil {
			t.Fatal(err)
		}
		if got.Title != "Shirt - Blue" || got.PriceCents == nil || *got.PriceCents != 1999 {
			t.Errorf("Fetch(%s) = %+v", link, got)
		}
	}
}

func TestFetchRunsFourAtOnce(t *testing.T) {
	t.Parallel()
	const running = 4
	arrived := make(chan struct{}, running+1)
	release := make(chan struct{})
	srv := serve(t, map[string]http.HandlerFunc{"/": func(w http.ResponseWriter, r *http.Request) {
		arrived <- struct{}{}
		select {
		case <-release:
		case <-r.Context().Done():
		}
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<title>held</title>"))
	}})
	c := testClient(Options{}, srv)
	done := make(chan error, running)
	for range running {
		go func() {
			_, err := c.Fetch(t.Context(), srv.URL)
			done <- err
		}()
	}
	for range running {
		<-arrived
	}

	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	_, err := c.Fetch(ctx, srv.URL)
	if !errors.Is(err, ErrFetch) || !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("the fifth = %v, want ErrFetch at its timeout", err)
	}
	if len(arrived) != 0 {
		t.Error("the fifth reached the shop")
	}

	close(release)
	for range running {
		if err := <-done; err != nil {
			t.Error(err)
		}
	}
	// The slots are free again.
	if _, err := c.Fetch(t.Context(), srv.URL); err != nil {
		t.Errorf("after the four = %v", err)
	}
}

func TestFetchImage(t *testing.T) {
	t.Parallel()
	big := pngBytes(t, 8001, 1)
	edge := pngBytes(t, 8000, 1)
	tests := []struct {
		name        string
		opts        Options
		contentType string
		data        []byte
		wantType    string
	}{
		{"png", Options{}, "image/png", pngBytes(t, 2, 2), "image/png"},
		{"webp", Options{}, "image/webp", webpBytes, "image/webp"},
		{"side at the limit", Options{}, "image/png", edge, "image/png"},
		{"side over the limit", Options{}, "image/png", big, ""},
		{"svg", Options{}, "image/svg+xml", []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`), ""},
		{"svg named png", Options{}, "image/png", []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`), ""},
		{"wrong magic", Options{}, "image/png", []byte("not an image at all, just text"), ""},
		{"header and bytes disagree", Options{}, "image/jpeg", pngBytes(t, 2, 2), ""},
		{"truncated png", Options{}, "image/png", pngBytes(t, 2, 2)[:20], ""},
		{"over the byte limit", Options{MaxImage: 50}, "image/png", pngBytes(t, 20, 20), ""},
		{"html as image", Options{}, "text/html", []byte("<html></html>"), ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			srv := serve(t, map[string]http.HandlerFunc{
				"/": body("text/html", page("/img")),
				"/img": func(w http.ResponseWriter, _ *http.Request) {
					w.Header().Set("Content-Type", tt.contentType)
					_, _ = w.Write(tt.data)
				},
			})
			got, err := testClient(tt.opts, srv).Fetch(t.Context(), srv.URL)
			if err != nil {
				t.Fatalf("the preview must succeed: %v", err)
			}
			if got.Title != "T" {
				t.Errorf("title = %q", got.Title)
			}
			switch {
			case tt.wantType == "" && got.Image != nil:
				t.Errorf("image = %s, want none", got.Image.ContentType)
			case tt.wantType != "" && (got.Image == nil || got.Image.ContentType != tt.wantType || !bytes.Equal(got.Image.Data, tt.data)):
				t.Errorf("image = %+v, want %s", got.Image, tt.wantType)
			}
		})
	}
}

func TestFetchContextCanceled(t *testing.T) {
	t.Parallel()
	srv := serve(t, map[string]http.HandlerFunc{"/": body("text/html", "<title>x</title>")})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := testClient(Options{}, srv).Fetch(ctx, srv.URL); !errors.Is(err, ErrFetch) {
		t.Errorf("err = %v, want ErrFetch", err)
	}
}

func TestTransportIgnoresProxy(t *testing.T) {
	t.Setenv("HTTP_PROXY", "http://127.0.0.1:9")
	t.Setenv("HTTPS_PROXY", "http://127.0.0.1:9")
	c := New(Options{})
	if c.http.Transport.(*http.Transport).Proxy != nil {
		t.Error("the transport has a proxy func")
	}
}

func TestFetchPicture(t *testing.T) {
	t.Parallel()
	data := pngBytes(t, 3, 3)
	var lang []string
	srv := serve(t, map[string]http.HandlerFunc{
		"/img": func(w http.ResponseWriter, r *http.Request) {
			lang = r.Header.Values("Accept-Language")
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(data)
		},
	})
	// A body of exactly the limit passes, and the language of the owner stays at home.
	got, err := testClient(Options{}, srv).FetchPicture(WithAcceptLanguage(t.Context(), "de-DE"), srv.URL+"/img", int64(len(data)))
	if err != nil || !bytes.Equal(got, data) {
		t.Fatalf("FetchPicture = %d bytes, %v", len(got), err)
	}
	if len(lang) != 0 {
		t.Errorf("Accept-Language = %v, want none", lang)
	}
}

func TestFetchPictureRefusals(t *testing.T) {
	t.Parallel()
	data := pngBytes(t, 3, 3)
	tests := []struct {
		name    string
		handler http.HandlerFunc
		limit   int64
	}{
		{"one byte over the limit", body("image/png", string(data)), int64(len(data)) - 1},
		{"html", body("text/html", "<title>x</title>"), 1 << 20},
		{"status 404", func(w http.ResponseWriter, r *http.Request) { http.NotFound(w, r) }, 1 << 20},
		{"redirect to a refused port", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "http://example.com:22/", http.StatusFound)
		}, 1 << 20},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			srv := serve(t, map[string]http.HandlerFunc{"/": tt.handler})
			got, err := testClient(Options{}, srv).FetchPicture(t.Context(), srv.URL, tt.limit)
			if !errors.Is(err, ErrFetch) || got != nil {
				t.Errorf("FetchPicture = %d bytes, %v, want ErrFetch", len(got), err)
			}
		})
	}
}

func TestFetchPictureRefusesARedirectToARefusedAddress(t *testing.T) {
	t.Parallel()
	srv := serve(t, map[string]http.HandlerFunc{"/": func(w http.ResponseWriter, r *http.Request) {
		// The port is the one of the server, so only the address is refused.
		w.Header().Set("Location", "http://"+strings.Replace(r.Host, "127.0.0.1", "127.0.0.2", 1)+"/")
		w.WriteHeader(http.StatusFound)
	}})
	c := New(Options{Allow: func(a netip.Addr) bool { return a == netip.MustParseAddr("127.0.0.1") }})
	c.extraPort = portOf(srv)
	if _, err := c.FetchPicture(t.Context(), srv.URL, 1<<20); !errors.Is(err, ErrFetch) || !errors.Is(err, errBlocked) {
		t.Errorf("err = %v, want ErrFetch for a blocked address", err)
	}
}

func TestFetchPictureGuard(t *testing.T) {
	t.Parallel()
	srv := serve(t, map[string]http.HandlerFunc{"/": body("image/png", "x")})
	c := New(Options{})
	c.extraPort = portOf(srv)
	if _, err := c.FetchPicture(t.Context(), srv.URL, 1<<20); !errors.Is(err, ErrFetch) {
		t.Errorf("loopback = %v, want ErrFetch", err)
	}
	if _, err := c.FetchPicture(t.Context(), "file:///etc/passwd", 1<<20); !errors.Is(err, ErrInvalidURL) {
		t.Errorf("file link = %v, want ErrInvalidURL", err)
	}
}

func TestAvatarOriginAndDial(t *testing.T) {
	t.Parallel()
	const issuer = "https://EXAMPLE.org:443/realms/demo"
	if !AvatarURL(issuer, "https://example.org/a.png") {
		t.Fatal("default HTTPS port")
	}
	for _, raw := range []string{"http://example.org/a", "https://example.org:8443/a", "https://example.org.evil.test/a", "https://user@example.org/a", "https://example.org/a?", "https://example.org/a#", "https://example.org/a;session=1", "https://example.org/a?code=x"} {
		if AvatarURL(issuer, raw) {
			t.Errorf("accepted %s", raw)
		}
	}
	var calls atomic.Int32
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Method != "GET" || r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" {
			t.Error("non-anonymous request")
		}
		switch r.URL.Path {
		case "/redirect":
			http.Redirect(w, r, "/ok", http.StatusFound)
		case "/slow":
			<-r.Context().Done()
		case "/large":
			_, _ = w.Write([]byte("abcd"))
		default:
			_, _ = w.Write([]byte("abc"))
		}
	}))
	defer srv.Close()
	fetch := func(c *Client, path string) []byte { return c.Avatar(t.Context(), srv.URL, srv.URL+path) }
	if fetch(New(Options{}), "/ok") != nil || calls.Load() != 0 {
		t.Fatal("loopback reached")
	}
	c := New(Options{Allow: func(a netip.Addr) bool { return a.IsLoopback() }, MaxImage: 3, Timeout: time.Second})
	c.http.Transport.(*http.Transport).TLSClientConfig = srv.Client().Transport.(*http.Transport).TLSClientConfig.Clone()
	if string(fetch(c, "/ok")) != "abc" {
		t.Fatal("missing image bytes")
	}
	for _, path := range []string{"/redirect", "/large", "/slow"} {
		if fetch(c, path) != nil {
			t.Errorf("accepted %s", path)
		}
	}
	if calls.Load() != 4 {
		t.Fatal("followed redirect or retried")
	}
}
