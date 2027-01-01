// SPDX-License-Identifier: Apache-2.0

// Package app wires the services of My Wishes into one HTTP handler.
package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ostendorf-cloud/accounts-go"

	"github.com/ostendorf-cloud/my-wishes/internal/accountmail"
	"github.com/ostendorf-cloud/my-wishes/internal/api/gen"
	"github.com/ostendorf-cloud/my-wishes/internal/auth"
	"github.com/ostendorf-cloud/my-wishes/internal/config"
	"github.com/ostendorf-cloud/my-wishes/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/my-wishes/internal/guest"
	"github.com/ostendorf-cloud/my-wishes/internal/httpserver"
	"github.com/ostendorf-cloud/my-wishes/internal/mcp"
	"github.com/ostendorf-cloud/my-wishes/internal/metrics"
	"github.com/ostendorf-cloud/my-wishes/internal/owner"
	"github.com/ostendorf-cloud/my-wishes/internal/picture"
	"github.com/ostendorf-cloud/my-wishes/internal/preview"
)

// The three services are all called Service in their package, and an embedded field takes the name of
// its type. The aliases give the fields three names.
type (
	authHandlers  = auth.Service
	ownerHandlers = owner.Service
	guestHandlers = guest.Service
)

// Handlers implements every operation of the contract. The three services have no method in common.
type Handlers struct {
	*authHandlers
	*ownerHandlers
	*guestHandlers
}

var _ gen.StrictServerInterface = Handlers{}

// Options are the inputs of New.
type Options struct {
	Mail      accounts.Mail
	Config    config.Config
	Pool      *pgxpool.Pool
	Logger    *slog.Logger
	Metrics   *httpserver.Metrics
	Lifecycle *httpserver.Lifecycle
	// Pictures is the object store of the wish pictures. Nil turns pictures off.
	Pictures picture.Store
	// Previewer fetches the page of a shop link. It is a preview.Client of the default options when nil.
	Previewer owner.Previewer
	// OIDCTransport defaults to http.DefaultTransport when nil.
	OIDCTransport http.RoundTripper
	AvatarOptions preview.Options
	// Now is the clock of the services. It is time.Now when nil.
	Now func() time.Time
}

// App is the assembled server side.
type App struct {
	// Handler serves the API at the configured origin or below /api on the app host.
	Handler http.Handler
	// Auth removes expired sessions, deleted accounts and old refusals.
	Auth interface {
		RunCleanup(context.Context, time.Duration)
	}
	// CloseMail drains mail after the last request.
	CloseMail func(time.Time)
	// Owner is kept for the clean-up of unused pictures.
	Owner *owner.Service
}

// New builds the handler of the API.
func New(ctx context.Context, opts Options) (*App, error) {
	cfg := opts.Config
	domain := metrics.New(opts.Metrics.Registry())
	cookies := auth.Cookies{Insecure: cfg.InsecureCookies, SessionTTL: cfg.SessionTTL}
	var oidcOptions *auth.OIDCOptions
	if o := cfg.OIDC; o.Enabled() {
		if len(cfg.AllowedOrigins) == 0 {
			return nil, fmt.Errorf("build the sign-in: OIDC needs an allowed origin to return to")
		}
		oidcOptions = &auth.OIDCOptions{
			Transport:     opts.OIDCTransport,
			AvatarOptions: opts.AvatarOptions,
			Issuer:        o.Issuer, ClientID: o.ClientID, ClientSecret: o.ClientSecret.Reveal(),
			Kind: o.Kind, Name: o.Name, RedirectURL: o.RedirectURL, AppOrigin: cfg.AllowedOrigins[0],
			RequiredClaim: o.RequiredClaim, RequiredValue: o.RequiredValue,
		}
	}
	authOptions := auth.Options{
		APIURL: cfg.APIURL, DB: opts.Pool, Cookies: cookies, Logger: opts.Logger,
		Limiter:         auth.NewLimiter(cfg.AuthAttempts, cfg.AuthWindow, opts.Now),
		ClientIPHeader:  cfg.ClientIPHeader,
		AccountsCreated: domain.AccountsCreated,
		APIKeysCreated:  domain.APITokens,
		TOTPKey:         cfg.TOTPKeyValue(),
		TokenFailures:   domain.McpAuthFailures,
		Now:             opts.Now,
		OIDC:            oidcOptions,
		SignupEnabled:   cfg.SignupEnabled,
	}
	previewer := opts.Previewer
	if previewer == nil {
		previewer = preview.New(preview.Options{})
	}
	if len(cfg.AllowedOrigins) == 0 {
		return nil, fmt.Errorf("missing browser origin")
	}
	if cfg.SMTP.Host != "" {
		authOptions.Mail = opts.Mail
		if authOptions.Mail == nil {
			authOptions.Mail = accountmail.Sender{SMTP: cfg.SMTP, Origin: cfg.AllowedOrigins[0]}
		}
	}
	ownerService := owner.New(owner.Options{
		AppOrigin:                cfg.AllowedOrigins[0],
		EmailConfirmationEnabled: authOptions.Mail != nil,
		DB:                       opts.Pool, Metrics: domain, Pictures: opts.Pictures, Previewer: previewer,
		Logger: opts.Logger, Now: opts.Now,
	})

	authService, err := auth.NewBrowserAccounts(ctx, authOptions, cfg.AllowedOrigins[0], accounts.DeletionConfig{Cleanup: ownerService.CleanupAccount})
	if err != nil {
		return nil, fmt.Errorf("build the sign-in: %w", err)
	}
	mcpServer := mcp.NewServer(mcp.Options{
		Owner: ownerService, Q: sqlcgen.New(opts.Pool), Logger: opts.Logger, Refused: domain.McpRefusals, Now: opts.Now,
	})
	handler, err := httpserver.New(httpserver.Options{
		Logger:         opts.Logger,
		Metrics:        opts.Metrics,
		AllowedOrigins: cfg.AllowedOrigins,
		AllowedHosts:   cfg.AllowedHosts,
		APIURL:         cfg.APIURL,
		CSRFCookie:     cookies.CSRFName(),
		API: Handlers{
			ownerHandlers: ownerService,
			guestHandlers: guest.New(guest.Options{
				DB: opts.Pool, Cookies: cookies, Metrics: domain, Pictures: opts.Pictures, Logger: opts.Logger,
				Limiter:        auth.NewLimiter(cfg.GuestWrites, cfg.GuestWindow, opts.Now),
				ClientIPHeader: cfg.ClientIPHeader,
				Now:            opts.Now,
			}),
		},
		Accounts: authService, Sessions: authService,
		RESTKey:   authService.AuthenticateREST,
		MCP:       mcpServer.Handler(authService, httpserver.WriteProblem),
		Lifecycle: opts.Lifecycle,
	})
	if err != nil {
		return nil, err
	}
	return &App{Handler: handler, Auth: authService, CloseMail: authService.CloseMail, Owner: ownerService}, nil
}
