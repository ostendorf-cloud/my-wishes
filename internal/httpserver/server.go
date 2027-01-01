// SPDX-License-Identifier: Apache-2.0

// Package httpserver builds the HTTP side of the server: the router, the middleware, the health
// endpoints and the metrics.
package httpserver

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/ostendorf-cloud/my-wishes/internal/api/gen"
	"github.com/ostendorf-cloud/my-wishes/internal/auth"
	"github.com/ostendorf-cloud/my-wishes/internal/problem"
	"github.com/ostendorf-cloud/my-wishes/internal/reqctx"
)

const (
	// APIBasePath is the internal mount and the public prefix on a single host.
	APIBasePath = "/api"
	// MCPPath is where the MCP endpoint is mounted.
	MCPPath           = APIBasePath + "/mcp"
	readHeaderTimeout = 10 * time.Second
	idleTimeout       = 2 * time.Minute
	readyTimeout      = 2 * time.Second
	bodyTimeout       = 30 * time.Second
)

// Pinger checks that a backing service answers.
type Pinger interface {
	Ping(ctx context.Context) error
}

// Authenticator finds the session of a request.
type Authenticator interface {
	Authenticate(ctx context.Context, r *http.Request) (auth.Session, error)
	CheckCSRF(r *http.Request, session auth.Session) error
}

// The generated router omits the shared operations. Register their templates
// for observation while the account handler retains its own request validation.
var accountPatterns = []string{
	"GET /api/v1/sign-in-methods",
	"GET /api/v1/accounts/current/sign-in-methods",
	"GET /api/v1/accounts/current/deletion",
	"POST /api/v1/accounts/current/deletion",
	"DELETE /api/v1/accounts/current/deletion",
	"POST /api/v1/account-deletions/preview",
	"POST /api/v1/account-deletions/confirm",
	"POST /api/v1/accounts/current/email-confirmation",
	"POST /api/v1/email-confirmations/confirm",
	"POST /api/v1/accounts/current/deletion/oidc/start",
	"POST /api/v1/accounts/current/credential-changes/oidc/start",
	"POST /api/v1/accounts/current/totp/recovery-codes",
	"POST /api/v1/accounts/current/oidc/unlink",
	"GET /api/v1/accounts/current/profile",
	"PUT /api/v1/accounts/current/profile",
	"PUT /api/v1/accounts/current/profile/picture",
	"DELETE /api/v1/accounts/current/profile/picture",
	"GET /api/v1/accounts/{account_id}/pictures/{picture_version}",
	"GET /api/v1/accounts/current/api-keys",
	"POST /api/v1/accounts/current/api-keys",
	"DELETE /api/v1/accounts/current/api-keys/{id}",
	"POST /api/v1/accounts",
	"GET /api/v1/sessions",
	"POST /api/v1/sessions/logout-all",
	"POST /api/v1/sessions",
	"GET /api/v1/sessions/current",
	"DELETE /api/v1/sessions/current",
	"POST /api/v1/accounts/current/password",
	"POST /api/v1/sessions/complete",
	"POST /api/v1/accounts/current/totp-enrollments",
	"POST /api/v1/accounts/current/totp-enrollments/confirm",
	"POST /api/v1/accounts/current/totp/disable",
	"POST /api/v1/sessions/oidc/start",
	"POST /api/v1/accounts/current/oidc/start",
	"POST /api/v1/oidc/results",
}

// Options are the inputs of the API handler.
type Options struct {
	Logger         *slog.Logger
	Metrics        *Metrics
	AllowedOrigins []string
	AllowedHosts   []string
	APIURL         string
	CSRFCookie     string
	// API answers the operations of the contract.
	API gen.StrictServerInterface
	// Sessions authenticates the operations that need a session.
	Sessions Authenticator
	// RESTKey authenticates owner operations that explicitly accept a full key.
	RESTKey func(context.Context, *http.Request) (auth.Session, error)
	// Accounts serves the versioned shared account operations.
	Accounts http.Handler
	// MCP serves the MCP endpoint at MCPPath. It checks the API token itself. Nil leaves the path to
	// the contract, which answers not found.
	MCP http.Handler
	// NewID makes a request ID. The default is a UUIDv7.
	NewID func() string
	// Lifecycle tells the handlers about the shutdown. The default never ends.
	Lifecycle *Lifecycle
}

// New builds the handler of the API below APIBasePath, with its middleware.
func New(opts Options) (http.Handler, error) {
	if opts.Logger == nil {
		opts.Logger = slog.New(slog.DiscardHandler)
	}
	if opts.NewID == nil {
		opts.NewID = NewRequestID
	}
	if opts.Lifecycle == nil {
		opts.Lifecycle = NewLifecycle()
	}
	spec, err := gen.GetSpec()
	if err != nil {
		return nil, fmt.Errorf("load the embedded contract: %w", err)
	}
	requirements := securityOf(spec)

	strict := gen.NewStrictHandlerWithOptions(opts.API, []gen.StrictMiddlewareFunc{
		contextMiddleware(), securityMiddleware(requirements, opts),
	}, gen.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  requestError,
		ResponseErrorHandlerFunc: WriteProblem,
	})
	mux := http.NewServeMux()
	handler := gen.HandlerWithOptions(strict, gen.StdHTTPServerOptions{
		BaseURL:    APIBasePath,
		BaseRouter: mux,
		ErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			requestError(w, r, err)
		},
	})
	// A path or a method the contract does not know gets the problem answer, not the plain text of the mux.
	root := http.NewServeMux()
	if opts.Accounts != nil {
		accountHandler := http.StripPrefix(APIBasePath, opts.Accounts)
		for _, pattern := range accountPatterns {
			mux.Handle(pattern, accountHandler)
		}
		root.Handle(APIBasePath+"/v1/", accountHandler)
		root.Handle(APIBasePath+"/auth/", accountHandler)
		root.Handle(APIBasePath+"/me", handler)
		for _, path := range []string{"/tokens", "/tokens/", "/me/"} {
			root.HandleFunc(APIBasePath+path, func(w http.ResponseWriter, r *http.Request) { WriteProblem(w, r, ErrNotFound) })
		}
	}
	if opts.MCP != nil {
		root.Handle(MCPPath, opts.MCP)
	}
	root.HandleFunc(APIBasePath+"/", func(w http.ResponseWriter, r *http.Request) {
		if _, pattern := mux.Handler(r); pattern == "" {
			WriteProblem(w, r, ErrNotFound)
			return
		}
		handler.ServeHTTP(w, r)
	})
	root.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { WriteProblem(w, r, ErrNotFound) })

	route := func(r *http.Request) string {
		if opts.MCP != nil && r.URL.Path == MCPPath {
			return MCPPath
		}
		if _, pattern := mux.Handler(r); pattern != "" {
			return pattern
		}
		return "unmatched"
	}
	bearerRoutes := map[string]bool{}
	for path, item := range spec.Paths.Map() {
		for method, op := range item.Operations() {
			bearerRoutes[method+" "+APIBasePath+path] = requirements[op.OperationID].bearer
		}
	}
	return chain(root,
		publicAPI(opts),
		recoverMiddleware(),
		requestIDMiddleware(opts.Logger, opts.NewID),
		observeMiddleware(opts.Metrics, route),
		hostMiddleware(publicHosts(opts)),
		securityHeadersMiddleware(),
		corsMiddleware(opts),
		originMiddleware(opts.AllowedOrigins, func(r *http.Request) bool { _, pattern := mux.Handler(r); return bearerRoutes[pattern] }),
		bodyLimitMiddleware(),
		lifecycleMiddleware(opts.Lifecycle),
	), nil
}

// NewServer wraps a handler in the server with the timeouts of the API.
func NewServer(addr string, h http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           h,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       bodyTimeout,
		WriteTimeout:      bodyTimeout,
		IdleTimeout:       idleTimeout,
	}
}

// NewMetricsHandler serves health, readiness and the metrics. They are on a port of their own, so
// the ingress never routes them to the internet.
func NewMetricsHandler(m *Metrics, db Pinger, lc *Lifecycle) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", healthz)
	mux.HandleFunc("GET /readyz", readyz(db, lc))
	mux.Handle("GET /metrics", m.Handler())
	return mux
}

// requirement says what an operation needs from the caller.
type requirement struct {
	bearer  bool
	invalid bool
	session bool
	csrf    bool
}

// securityOf reads, for every operation of the contract, whether it needs a session and a CSRF token.
// The contract is the one place that says so: a new operation needs no code here.
func securityOf(spec *openapi3.T) map[string]requirement {
	out := map[string]requirement{}
	for _, item := range spec.Paths.Map() {
		for _, op := range item.Operations() {
			var req requirement
			if op.Security != nil {
				for _, alt := range *op.Security {
					_, cookie := alt["session"]
					_, csrf := alt["csrf"]
					_, key := alt["fullKey"]
					switch {
					case key && len(alt) == 1:
						req.bearer = true
					case cookie && (len(alt) == 1 || csrf && len(alt) == 2):
						req.session = true
						req.csrf = req.csrf || csrf
					default:
						req.invalid = true
					}
				}
			}
			out[op.OperationID] = req
		}
	}
	return out
}

// contextMiddleware hands the writer and the request to the handlers, which need them for cookies.
func contextMiddleware() gen.StrictMiddlewareFunc {
	return func(next gen.StrictHandlerFunc, _ string) gen.StrictHandlerFunc {
		return func(ctx context.Context, w http.ResponseWriter, r *http.Request, args any) (any, error) {
			return next(reqctx.With(ctx, w, r), w, r, args)
		}
	}
}

// securityMiddleware answers 401 for an operation that needs a session and has none, and 403 for a
// writing operation without the CSRF token of the session. The handler then reads the session from
// the context.
func securityMiddleware(reqs map[string]requirement, opts Options) gen.StrictMiddlewareFunc {
	return func(next gen.StrictHandlerFunc, operationID string) gen.StrictHandlerFunc {
		req, known := reqs[operationID]
		return func(ctx context.Context, w http.ResponseWriter, r *http.Request, args any) (any, error) {
			if !known || req.invalid || req.bearer && !req.session {
				// A contract without security for this operation: refuse rather than guess.
				return nil, ErrInternal
			}
			if _, present := r.Header["Authorization"]; req.bearer && present {
				if opts.RESTKey == nil {
					return nil, problem.ErrUnauthenticated
				}
				sess, err := opts.RESTKey(ctx, r)
				if err != nil {
					return nil, err
				}
				ctx = auth.WithSession(ctx, sess)
			} else if req.session {
				sess, err := opts.Sessions.Authenticate(ctx, r)
				if err != nil {
					return nil, err
				}
				if req.csrf {
					if err := opts.Sessions.CheckCSRF(r, sess); err != nil {
						return nil, err
					}
				}
				ctx = auth.WithSession(ctx, sess)
			}
			return next(ctx, w, r, args)
		}
	}
}
