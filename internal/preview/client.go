// SPDX-License-Identifier: Apache-2.0

package preview

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"syscall"
	"time"
)

const (
	maxURLLength = 2000
	maxRedirects = 5

	defaultTimeout       = 10 * time.Second
	defaultDialTimeout   = 3 * time.Second
	defaultTLSTimeout    = 5 * time.Second
	defaultHeaderTimeout = 5 * time.Second

	defaultMaxPage  = 4 << 20
	defaultMaxImage = 2 << 20

	// maxConcurrent bounds the previews that run at once, and with them the memory that the pages
	// and pictures of all owners take together.
	maxConcurrent = 4

	userAgent = "my-wishes-preview"
)

var (
	// ErrInvalidURL is a link that is not an http or https address of the allowed shape.
	ErrInvalidURL = errors.New("preview: invalid address")
	// ErrFetch is every failure to get a page: a blocked address, an unreachable host, a timeout, a
	// status other than 2xx, a wrong type and a picture that is too large.
	ErrFetch = errors.New("preview: fetch failed")

	// errRefused is a shop that answers but does not give its page to the server.
	errRefused = fmt.Errorf("%w: refused by the shop", ErrFetch)

	errBlocked = errors.New("address not allowed")
)

// Options configures a Client. The zero value is the production setting.
type Options struct {
	// Allow decides which addresses a connection may reach. It is Allowed when nil. Tests replace
	// it to reach an httptest server on loopback.
	Allow func(netip.Addr) bool
	// RootCAs defaults to the system trust store.
	RootCAs *x509.CertPool
	// Timeout bounds the whole preview, the picture included.
	Timeout       time.Duration
	DialTimeout   time.Duration
	TLSTimeout    time.Duration
	HeaderTimeout time.Duration
	// MaxPage and MaxImage cap the bytes read of the page and of the picture. A longer page is cut
	// at MaxPage and used, a longer picture is refused.
	MaxPage  int64
	MaxImage int64
}

// Client fetches pages and pictures behind the guard. It is safe for concurrent use.
type Client struct {
	http     *http.Client
	timeout  time.Duration
	maxPage  int64
	maxImage int64
	// slots holds one value for each preview that runs.
	slots chan struct{}
	// extraPort is one more port that a link may use. Only tests set it: httptest listens on a
	// random port.
	extraPort string
}

// New builds a Client. Its transport ignores the proxy settings of the environment, and its dialer
// refuses every address that Allow refuses at the moment of the connection, so a name that
// resolves to a private address, a redirect to one and a changing DNS answer are all refused.
func New(o Options) *Client {
	allow := o.Allow
	if allow == nil {
		allow = Allowed
	}
	c := &Client{slots: make(chan struct{}, maxConcurrent)}
	c.timeout = orDefault(o.Timeout, defaultTimeout)
	c.maxPage = orDefault(o.MaxPage, defaultMaxPage)
	c.maxImage = orDefault(o.MaxImage, defaultMaxImage)
	dialer := &net.Dialer{
		Timeout: orDefault(o.DialTimeout, defaultDialTimeout),
		Control: func(_, address string, _ syscall.RawConn) error {
			ap, err := netip.ParseAddrPort(address)
			if err != nil || !allow(ap.Addr()) {
				return errBlocked
			}
			return nil
		},
	}
	var tlsConfig *tls.Config
	if o.RootCAs != nil {
		tlsConfig = &tls.Config{RootCAs: o.RootCAs, MinVersion: tls.VersionTLS12}
	}
	c.http = &http.Client{
		Transport: &http.Transport{
			Proxy:                 nil,
			TLSClientConfig:       tlsConfig,
			DialContext:           dialer.DialContext,
			ForceAttemptHTTP2:     true,
			TLSHandshakeTimeout:   orDefault(o.TLSTimeout, defaultTLSTimeout),
			ResponseHeaderTimeout: orDefault(o.HeaderTimeout, defaultHeaderTimeout),
			MaxIdleConns:          10,
			IdleConnTimeout:       30 * time.Second,
		},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) > maxRedirects {
				return fmt.Errorf("more than %d redirects", maxRedirects)
			}
			// The owner's link was valid and the fetch failed, so the cause must not match
			// ErrInvalidURL: it is quoted as text.
			if _, err := c.checkURL(req.URL.String()); err != nil {
				return fmt.Errorf("redirect refused: %v", err) //nolint:errorlint // The cause is not wrapped on purpose.
			}
			return nil
		},
	}
	return c
}

func orDefault[T int64 | time.Duration](v, def T) T {
	if v <= 0 {
		return def
	}
	return v
}

// checkURL parses a link and refuses what a preview may not fetch: another scheme than http and
// https, a user name, a port other than 80 and 443, an empty host and an address over 2000
// characters.
func (c *Client) checkURL(raw string) (*url.URL, error) {
	if len(raw) > maxURLLength {
		return nil, fmt.Errorf("%w: too long", ErrInvalidURL)
	}
	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidURL, err)
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https":
	default:
		return nil, fmt.Errorf("%w: scheme %q", ErrInvalidURL, u.Scheme)
	}
	if u.User != nil {
		return nil, fmt.Errorf("%w: user info", ErrInvalidURL)
	}
	if u.Hostname() == "" {
		return nil, fmt.Errorf("%w: no host", ErrInvalidURL)
	}
	if p := u.Port(); p != "" && p != "80" && p != "443" && p != c.extraPort {
		return nil, fmt.Errorf("%w: port %s", ErrInvalidURL, p)
	}
	return u, nil
}

// CheckURL reports ErrInvalidURL for a link that a preview may not fetch. It makes no connection.
func CheckURL(raw string) error {
	_, err := (&Client{}).checkURL(raw)
	return err
}

// overLimit says what get does with a body that is longer than its limit.
type overLimit int

const (
	refuseOverLimit overLimit = iota
	cutOverLimit
)

// response is a body that was read within its cap.
type response struct {
	url         *url.URL
	contentType string
	mediaType   string
	body        []byte
}

// FetchPicture downloads the file at rawURL and returns its bytes, at most limit. It is one request
// behind the same guard as Fetch. The caller decides from the bytes whether it is a picture.
func (c *Client) FetchPicture(ctx context.Context, rawURL string, limit int64) ([]byte, error) {
	u, err := c.checkURL(rawURL)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	// A body over the limit is an error: a picture is never cut.
	r, err := c.get(ctx, u, acceptImages, "", limit, refuseOverLimit, imageTypes...)
	if err != nil {
		return nil, err
	}
	return r.body, nil
}

// get fetches u and reads at most limit bytes of a 2xx answer whose media type is one of types.
// The body of a refused answer is not read: the response then holds the final address only.
func (c *Client) get(ctx context.Context, u *url.URL, accept, lang string, limit int64, over overLimit, types ...string) (response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return response{}, fmt.Errorf("%w: %w", ErrFetch, err)
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", accept)
	if lang != "" {
		req.Header.Set("Accept-Language", lang)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		// The error of the client quotes the whole address. The cause goes to the log, which names
		// the host only.
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err
		}
		return response{}, fmt.Errorf("%w: %w", ErrFetch, err)
	}
	defer func() { _ = resp.Body.Close() }() // A read only body: there is nothing to flush.
	if refusal(resp) {
		return response{url: resp.Request.URL}, fmt.Errorf("%w: status %d", errRefused, resp.StatusCode)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return response{}, fmt.Errorf("%w: status %d", ErrFetch, resp.StatusCode)
	}
	ct := resp.Header.Get("Content-Type")
	mt, _, err := mime.ParseMediaType(ct)
	if err != nil || !contains(types, mt) {
		return response{}, fmt.Errorf("%w: content type %q", ErrFetch, ct)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return response{}, fmt.Errorf("%w: %w", ErrFetch, err)
	}
	if int64(len(body)) > limit {
		if over != cutOverLimit {
			return response{}, fmt.Errorf("%w: body over %d bytes", ErrFetch, limit)
		}
		body = body[:limit]
	}
	return response{url: resp.Request.URL, contentType: ct, mediaType: mt, body: body}, nil
}

// refusal reports an answer with which a shop or its robot protection turns the server away.
func refusal(resp *http.Response) bool {
	switch resp.StatusCode {
	case http.StatusForbidden, http.StatusTooManyRequests, http.StatusServiceUnavailable:
		return true
	}
	return strings.EqualFold(resp.Header.Get("Cf-Mitigated"), "challenge")
}

func contains(list []string, s string) bool {
	for _, e := range list {
		if e == s {
			return true
		}
	}
	return false
}

type langKey struct{}

// WithAcceptLanguage returns a context that makes the page request carry the given
// Accept-Language value, so the shop answers in the language of the owner.
func WithAcceptLanguage(ctx context.Context, value string) context.Context {
	return context.WithValue(ctx, langKey{}, value)
}

func acceptLanguage(ctx context.Context) string {
	v, _ := ctx.Value(langKey{}).(string)
	if len(v) > 200 || strings.ContainsAny(v, "\r\n") {
		return ""
	}
	return v
}
