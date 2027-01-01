// SPDX-License-Identifier: Apache-2.0

package preview

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// AvatarURL restricts anonymous profile imports to the issuer's HTTPS origin.
func AvatarURL(issuer, raw string) bool {
	parse := func(s string) (string, string) {
		u, err := url.Parse(s)
		if err != nil || len(s) > maxURLLength || u.Scheme != "https" || u.User != nil || strings.ContainsAny(s, "?#\\") || strings.HasSuffix(u.Host, ":") || strings.ContainsAny(u.Path, ";\\") {
			return "", ""
		}
		port := u.Port()
		if port == "" {
			port = "443"
		}
		return strings.TrimSuffix(strings.ToLower(u.Hostname()), "."), port
	}
	host, port := parse(issuer)
	target, p := parse(raw)
	return host != "" && target == host && port == p
}

// Avatar makes one attempt. A failed transfer must not delay sign-in with retries.
func (c *Client) Avatar(ctx context.Context, issuer, raw string) []byte {
	if !AvatarURL(issuer, raw) {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	select {
	case c.slots <- struct{}{}:
		defer func() { <-c.slots }()
	default:
		return nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return nil
	}
	client := http.Client{Transport: c.http.Transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		return nil
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK || res.ContentLength > c.maxImage {
		return nil
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, c.maxImage+1))
	if err != nil || int64(len(data)) > c.maxImage {
		return nil
	}
	return data
}
