// SPDX-License-Identifier: Apache-2.0

package httpserver

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/ostendorf-cloud/my-wishes/internal/api/gen"
)

func apiHost(opts Options) string {
	u, err := url.Parse(opts.APIURL)
	if err != nil {
		return ""
	}
	return u.Host
}

func publicHosts(opts Options) []string {
	if opts.APIURL == "" {
		return opts.AllowedHosts
	}
	return append(slices.Clone(opts.AllowedHosts), apiHost(opts))
}

// Translate before route matching, including metric labels and upload limits.
func publicAPI(opts Options) Middleware {
	host := apiHost(opts)
	return func(next http.Handler) http.Handler {
		if host == "" {
			return next
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.EqualFold(r.Host, host) && r.URL.Path != "/api" && !strings.HasPrefix(r.URL.Path, "/api/") {
				r = r.Clone(context.WithValue(r.Context(), translated{}, true))
				r.URL.Path = APIBasePath + r.URL.Path
				if r.URL.RawPath != "" {
					r.URL.RawPath = APIBasePath + r.URL.RawPath
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

type translated struct{}

func withProof(w http.ResponseWriter, r *http.Request, name string) http.ResponseWriter {
	out := &csrfWriter{ResponseWriter: w, name: name}
	if cookie, err := r.Cookie(name); err == nil {
		out.value = cookie.Value
	}
	return out
}

func rejectMovedAPI(w http.ResponseWriter, r *http.Request, apiURL string) bool {
	if apiURL == "" || r.Context().Value(translated{}) != nil {
		return false
	}
	WriteProblem(w, r, &Error{Code: gen.ApiMoved, Title: "The API has moved to " + apiURL})
	return true
}

type csrfWriter struct {
	http.ResponseWriter
	name, value string
	sent        bool
}

func (w *csrfWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
func (w *csrfWriter) WriteHeader(status int) {
	if !w.sent {
		w.sent = true
		h := w.Header()
		for _, cookie := range (&http.Response{Header: h}).Cookies() {
			if cookie.Name == w.name {
				w.value = cookie.Value
				if cookie.MaxAge < 0 || (cookie.MaxAge == 0 && !cookie.Expires.IsZero() && cookie.Expires.Before(time.Now())) {
					w.value = ""
				}
			}
		}
		h.Set(headerCSRF, w.value)
		if !slices.Contains(h.Values("Vary"), "Origin") {
			h.Add("Vary", "Origin")
		}
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *csrfWriter) Write(p []byte) (int, error) {
	if !w.sent {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(p)
}
