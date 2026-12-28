// SPDX-License-Identifier: Apache-2.0

package app

import (
	"fmt"

	"github.com/ostendorf-cloud/my-wishes/internal/auth"
	"github.com/ostendorf-cloud/my-wishes/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/my-wishes/internal/guest"
	"github.com/ostendorf-cloud/my-wishes/internal/httpserver"
	"github.com/ostendorf-cloud/my-wishes/internal/mcp"
	"github.com/ostendorf-cloud/my-wishes/internal/metrics"
	"github.com/ostendorf-cloud/my-wishes/internal/owner"
	"github.com/ostendorf-cloud/my-wishes/internal/preview"
)

// NewPrepared builds the pre-import release for compatibility tests only.
func NewPrepared(opts Options) (*App, error) {
	cfg := opts.Config
	domain := metrics.New(opts.Metrics.Registry())
	cookies := auth.Cookies{Insecure: cfg.InsecureCookies, SessionTTL: cfg.SessionTTL}
	var oidcOptions *auth.OIDCOptions
	if o := cfg.OIDC; o.Enabled() {
		if len(cfg.AllowedOrigins) == 0 {
			return nil, fmt.Errorf("build the sign-in: OIDC needs an allowed origin to return to")
		}
		oidcOptions = &auth.OIDCOptions{
			Issuer: o.Issuer, ClientID: o.ClientID, ClientSecret: o.ClientSecret.Reveal(),
			Name: o.Name, RedirectURL: o.RedirectURL, AppOrigin: cfg.AllowedOrigins[0],
			RequiredClaim: o.RequiredClaim, RequiredValue: o.RequiredValue,
		}
	}
	authService, err := auth.New(auth.Options{
		DB: opts.Pool, Cookies: cookies, Logger: opts.Logger,
		Limiter:         auth.NewLimiter(cfg.AuthAttempts, cfg.AuthWindow, opts.Now),
		ClientIPHeader:  cfg.ClientIPHeader,
		AccountsCreated: domain.AccountsCreated,
		TOTPKey:         cfg.TOTPKeyValue(),
		TokenFailures:   domain.McpAuthFailures,
		Now:             opts.Now,
		OIDC:            oidcOptions,
		SignupEnabled:   cfg.SignupEnabled,
	})
	if err != nil {
		return nil, fmt.Errorf("build the sign-in: %w", err)
	}
	previewer := opts.Previewer
	if previewer == nil {
		previewer = preview.New(preview.Options{})
	}
	ownerService := owner.New(owner.Options{
		DB: opts.Pool, Metrics: domain, Pictures: opts.Pictures, Previewer: previewer, Account: authService,
		Logger: opts.Logger, Now: opts.Now,
	})
	mcpServer := mcp.NewServer(mcp.Options{
		Owner: ownerService, Q: sqlcgen.New(opts.Pool), Logger: opts.Logger, Refused: domain.McpRefusals, Now: opts.Now,
	})
	handler, err := httpserver.New(httpserver.Options{
		Logger:         opts.Logger,
		Metrics:        opts.Metrics,
		AllowedOrigins: cfg.AllowedOrigins,
		AllowedHosts:   cfg.AllowedHosts,
		API: Handlers{
			authHandlers:  authService,
			ownerHandlers: ownerService,
			guestHandlers: guest.New(guest.Options{
				DB: opts.Pool, Cookies: cookies, Metrics: domain, Pictures: opts.Pictures, Logger: opts.Logger,
				Limiter:        auth.NewLimiter(cfg.GuestWrites, cfg.GuestWindow, opts.Now),
				ClientIPHeader: cfg.ClientIPHeader,
				Now:            opts.Now,
			}),
		},
		Sessions:  authService,
		MCP:       mcpServer.Handler(authService, httpserver.WriteProblem),
		Lifecycle: opts.Lifecycle,
	})
	if err != nil {
		return nil, err
	}
	return &App{Handler: handler, Auth: authService, Owner: ownerService}, nil
}
