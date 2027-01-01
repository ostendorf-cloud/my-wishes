// SPDX-License-Identifier: Apache-2.0

package auth

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"syscall"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/ostendorf-cloud/accounts-go"
	"golang.org/x/oauth2"

	"github.com/ostendorf-cloud/my-wishes/internal/picture"
	"github.com/ostendorf-cloud/my-wishes/internal/preview"
	"github.com/ostendorf-cloud/my-wishes/internal/token"
)

const (
	providerID       = "keycloak"
	providerLanding  = "/account/return"
	providerCallback = "/auth/oidc/callback"
)

type providerHandler struct {
	*oidcFlow
	Cookies
	logger      *slog.Logger
	clock       accounts.Clock
	store       accountBackend
	service     *accounts.Service
	fetchAvatar func(context.Context, string, string) []byte
	binding     [32]byte
	allow       func(context.Context, string) bool
	signup      bool
	box         *SecretBox
}

func withProvider(next http.Handler, opts Options, box *SecretBox, allow func(context.Context, string) bool, svc *accounts.Service) (http.Handler, error) {
	flow, err := newOIDCFlow(*opts.OIDC)
	if err != nil {
		return nil, err
	}
	store, ok := accounts.NewPostgres(opts.DB).(accountBackend)
	if !ok {
		return nil, errors.New("missing provider storage")
	}
	o := flow.opts
	binding := sha256.Sum256([]byte(strings.Join([]string{o.Issuer, o.ClientID, o.RedirectURL, o.RequiredClaim, o.RequiredValue, providerLanding}, "\x00")))
	p := &providerHandler{service: svc, fetchAvatar: preview.New(o.AvatarOptions).Avatar, logger: opts.Logger, oidcFlow: flow, Cookies: opts.Cookies, clock: accountClock(opts.Now), store: ownerStore{accountBackend: store, created: opts.AccountsCreated}, binding: binding, allow: allow, signup: opts.SignupEnabled, box: box}
	mux := http.NewServeMux()
	mux.Handle("/", next)
	mux.HandleFunc("GET "+providerCallback, p.callback)
	mux.HandleFunc("GET /v1/sign-in-methods", func(w http.ResponseWriter, _ *http.Request) {
		providerJSON(w, 200, map[string]any{"password": true, "signup": p.signup, "passkey": false, "password_reset": false, "providers": []any{p.label()}})
	})
	mux.HandleFunc("POST /v1/sessions/oidc/start", p.post(p.start))
	mux.HandleFunc("POST /v1/accounts/current/oidc/start", p.post(p.start))
	mux.HandleFunc("POST /v1/accounts/current/oidc/unlink", p.post(p.unlink))
	mux.HandleFunc("POST /v1/accounts/current/deletion/oidc/start", p.post(p.start))
	mux.HandleFunc("POST /v1/accounts/current/credential-changes/oidc/start", p.post(p.start))
	mux.HandleFunc("GET /v1/accounts/current/sign-in-methods", p.methods)
	mux.HandleFunc("POST /v1/oidc/results", p.post(p.redeem))
	return mux, nil
}

func (p *providerHandler) label() map[string]string {
	return map[string]string{"id": providerID, "display_name": p.opts.Name, "kind": p.opts.Kind}
}

func providerJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Cache-Control", "no-store")
	if status >= 400 {
		w.Header().Set("Content-Type", "application/problem+json")
	} else {
		w.Header().Set("Content-Type", "application/json")
	}
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func providerError(w http.ResponseWriter, status int, code string) {
	providerJSON(w, status, map[string]any{"code": code, "status": status, "detail": http.StatusText(status)})
}

// Provider responses, URLs and database errors can contain private values.
// Only report fixed reasons, error types and structured status codes.
func providerCause(err error) string {
	var pg *pgconn.PgError
	var exchange *oauth2.RetrieveError
	var network net.Error
	switch {
	case errors.As(err, &pg):
		return "SQLSTATE " + pg.Code
	case errors.As(err, &exchange) && exchange.Response != nil:
		return fmt.Sprintf("HTTP %d", exchange.Response.StatusCode)
	case errors.Is(err, syscall.ECONNREFUSED):
		return "connection refused"
	case errors.As(err, &network) && network.Timeout():
		return "timeout"
	case errors.Is(err, accounts.ErrUnauthorized):
		return "unauthorized"
	case errors.Is(err, accounts.ErrForbidden):
		return "forbidden"
	case errors.Is(err, accounts.ErrConflict):
		return "conflict"
	}
	for errors.Unwrap(err) != nil {
		err = errors.Unwrap(err)
	}
	return fmt.Sprintf("%T", err)
}

func (p *providerHandler) logFailure(w http.ResponseWriter, r *http.Request, reason string, err error) {
	log := p.logger.With("request_id", w.Header().Get("X-Request-ID"), "reason", reason)
	if err != nil {
		log = log.With("cause", providerCause(err))
	}
	log.WarnContext(r.Context(), "provider operation failed")
}

func (p *providerHandler) internal(w http.ResponseWriter, r *http.Request, reason string, err error) {
	p.logFailure(w, r, reason, err)
	providerError(w, 500, "internal")
}

type providerInput struct {
	Operation accounts.CredentialOperation `json:"operation"`
	Subject   string                       `json:"subject"`
	Password  string                       `json:"current_password"`
	Challenge string                       `json:"challenge"`
	Code      string                       `json:"totp_code"`
	Recovery  string                       `json:"recovery_code"`
	Provider  string                       `json:"provider"`
	Redirect  bool                         `json:"redirect"`
	Attempt   uuid.UUID                    `json:"attempt_id"`
}

func (p *providerHandler) post(fn func(http.ResponseWriter, *http.Request, providerInput)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if len(r.Header.Values("Origin")) != 1 || r.Header.Get("Origin") != p.opts.AppOrigin {
			providerError(w, 403, "forbidden")
			return
		}
		if !p.allow(r.Context(), "oidc") {
			providerError(w, 429, "limited")
			return
		}
		var input providerInput
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
		d.DisallowUnknownFields()
		if r.URL.RawQuery != "" || len(r.CookiesNamed(p.SessionName())) > 1 || d.Decode(&input) != nil || d.Decode(new(any)) != io.EOF {
			providerError(w, 400, "invalid")
			return
		}
		fn(w, r, input)
	}
}

func digest(value string) [32]byte { return sha256.Sum256([]byte(value)) }
func cookieDigest(r *http.Request, name string) [32]byte {
	v := r.CookiesNamed(name)
	if len(v) != 1 || !token.Valid(v[0].Value, tokenBytes) {
		return [32]byte{}
	}
	return digest(v[0].Value)
}

func (p *providerHandler) start(w http.ResponseWriter, r *http.Request, input providerInput) {
	if input.Provider != providerID || !input.Redirect || input.Attempt != uuid.Nil {
		providerError(w, 400, "invalid")
		return
	}
	ctx := r.Context()
	provider, err := p.discover(ctx)
	if err != nil {
		p.logFailure(w, r, "discovery failed", err)
		providerError(w, 502, "oidc_failed")
		return
	}
	id, err := uuid.NewV7()
	if err != nil {
		p.internal(w, r, "create attempt ID", err)
		return
	}
	state, nonce, browser, verifier := oauth2.GenerateVerifier(), oauth2.GenerateVerifier(), oauth2.GenerateVerifier(), oauth2.GenerateVerifier()
	now := p.clock.Now().UTC()
	a := accounts.OIDCAttempt{State: digest(state), Nonce: digest(nonce), Browser: digest(browser), Config: p.binding, Kind: "login", Provider: providerID, Issuer: p.opts.Issuer, ClientID: p.opts.ClientID, RedirectURI: p.opts.RedirectURL, Method: "S256", Verifier: &verifier, CreatedAt: now, ExpiresAt: now.Add(5 * time.Minute)}
	result := accounts.OIDCReturn{ID: id, Attempt: a, Path: providerLanding, Phase: "pending", SessionHash: cookieDigest(r, p.SessionName())}
	var c accounts.Credential
	var op accounts.CredentialOperation
	var proof accounts.Authorization
	options := []oauth2.AuthCodeOption{oidc.Nonce(nonce), oauth2.S256ChallengeOption(verifier)}
	if r.URL.Path != "/v1/sessions/oidc/start" {
		c, err = p.current(r)
		if err != nil {
			p.failure(w, r, "read session", err)
			return
		}
		result.Attempt.AccountID = c.ID
		options = append(options, oauth2.SetAuthURLParam("prompt", "login"), oauth2.SetAuthURLParam("max_age", "0"))
		switch r.URL.Path {
		case "/v1/accounts/current/oidc/start":
			result.Attempt.Kind = "link"
			op = accounts.LinkOIDC
			proof, err = p.authorize(c, input)
			if err != nil {
				p.failure(w, r, "authorize link", err)
				return
			}
		case "/v1/accounts/current/deletion/oidc/start":
			result.Attempt.Kind = "deletion"
		case "/v1/accounts/current/credential-changes/oidc/start":
			switch input.Operation {
			case accounts.RegisterPasskey, accounts.RemovePasskey:
				providerError(w, 403, "forbidden")
				return
			case accounts.LinkOIDC, accounts.UnlinkOIDC, accounts.SetupTOTP, accounts.DisableTOTP, accounts.RegenerateCodes, accounts.ChangePassword, accounts.CreateAPIKey:
				op = input.Operation
			default:
				providerError(w, 400, "invalid")
				return
			}
			result.Attempt.Kind = "credential"
			result.Operation = op
		}
	}
	if err := p.store.SaveReturn(ctx, result, c, p.clock, op, proof); err != nil {
		p.failure(w, r, "save return", err)
		return
	}
	http.SetCookie(w, p.expiringCookie(p.OIDCName(), browser, a.ExpiresAt.Sub(now), true, a.ExpiresAt))
	url := p.oauth(provider).AuthCodeURL(state, options...)
	providerJSON(w, 200, map[string]any{"authorization_url": url, "attempt_id": id})
}

func (p *providerHandler) callback(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	defer http.Redirect(w, r, p.opts.AppOrigin+providerLanding, http.StatusSeeOther)
	ctx := r.Context()
	q := r.URL.Query()
	if len(q["state"]) != 1 {
		p.logFailure(w, r, "invalid state", nil)
		return
	}
	if !p.allow(ctx, "oidc") {
		p.logFailure(w, r, "callback rate limited", nil)
		return
	}
	result, err := p.store.ClaimReturn(ctx, providerID, digest(q.Get("state")), cookieDigest(r, p.OIDCName()), p.clock.Now())
	if err != nil {
		p.logFailure(w, r, "claim return", err)
		return
	}
	a := result.Attempt
	result.Phase = "refused"
	switch {
	case q.Has("error"):
		p.logFailure(w, r, "provider returned an error", nil)
	case len(q["code"]) != 1 || q.Get("code") == "":
		p.logFailure(w, r, "missing authorization code", nil)
	case a.Config != p.binding || a.Method != "S256" || a.Verifier == nil:
		p.logFailure(w, r, "invalid attempt configuration", nil)
	case q.Has("iss") && (len(q["iss"]) != 1 || q.Get("iss") != p.opts.Issuer):
		p.logFailure(w, r, "callback issuer mismatch", nil)
	default:
		var fresh time.Time
		if a.Kind != "login" {
			fresh = a.CreatedAt
		}
		claims, reason, err := p.exchange(ctx, *a.Verifier, a.Nonce, q.Get("code"), fresh, p.clock.Now())
		switch {
		case err != nil:
			p.logFailure(w, r, reason, err)
			result.Phase = "failed"
		case claims.Allowed:
			result.Phase = "ready"
			result.Identity = accounts.Identity{Issuer: claims.Issuer, Subject: claims.Subject}
			// A known identity needs no email proof. An empty value cannot provision an account.
			if claims.EmailVerified {
				result.Email = claims.Email
				result.EmailVerified = true
				if a.Kind == "login" {
					result.ProfileSeed = claims.seed()
					if !p.opts.realm() {
						result.ProfileSeed.PictureURL = nil
					}
				}
			}
		default:
			p.logFailure(w, r, "required claim missing", nil)
		}
	}
	if err := p.store.FinishReturn(ctx, result, p.clock.Now()); err != nil {
		p.logFailure(w, r, "finish return", err)
	}
}

func (p *providerHandler) redeem(w http.ResponseWriter, r *http.Request, input providerInput) {
	ctx := r.Context()
	w.Header().Set("Referrer-Policy", "no-referrer")
	if input.Attempt.Version() != 7 || input.Provider != "" || input.Redirect {
		providerError(w, 400, "invalid")
		return
	}
	result, err := p.store.FindReturn(ctx, input.Attempt, cookieDigest(r, p.OIDCName()), p.clock.Now())
	if err != nil && !errors.Is(err, accounts.ErrUnauthorized) && !errors.Is(err, accounts.ErrForbidden) {
		p.internal(w, r, "find return", err)
		return
	}
	if err != nil || result.Path != providerLanding || result.Attempt.Config != p.binding || result.SessionHash != cookieDigest(r, p.SessionName()) {
		providerError(w, 410, "oidc_stale")
		return
	}
	var c accounts.Credential
	if result.Attempt.Kind != "login" {
		c, err = p.current(r)
		if err != nil && !errors.Is(err, accounts.ErrUnauthorized) && !errors.Is(err, accounts.ErrForbidden) {
			p.internal(w, r, "read return session", err)
			return
		}
		if err != nil || c.ID != result.Attempt.AccountID {
			providerError(w, 410, "oidc_stale")
			return
		}
	}
	if err := p.store.TakeReturn(ctx, result, p.clock.Now()); err != nil {
		if !errors.Is(err, accounts.ErrUnauthorized) {
			p.internal(w, r, "take return", err)
			return
		}
		providerError(w, 410, "oidc_stale")
		return
	}
	p.ClearOIDC(w)
	if result.Phase == "failed" {
		providerError(w, 502, "oidc_failed")
		return
	}
	if result.Phase != "ready" || result.Identity.Issuer != p.opts.Issuer {
		providerError(w, 403, "oidc_refused")
		return
	}
	if result.Attempt.Kind != "login" {
		p.finishChange(w, r, result, c)
		return
	}
	if err := p.login(ctx, w, result); err != nil {
		if !errors.Is(err, accounts.ErrUnauthorized) && !errors.Is(err, accounts.ErrForbidden) && !errors.Is(err, accounts.ErrConflict) {
			p.internal(w, r, "sign in identity", err)
			return
		}
		p.logFailure(w, r, "sign in identity", err)
		providerError(w, 403, "oidc_refused")
	}
}

func prepareProfile(seed accounts.ProfileSeed, data []byte) accounts.PreparedProfile {
	if len(data) != 0 {
		if release, ok := picture.TryAcquireDecodeTurn(); ok {
			defer release()
			return accounts.PrepareProfileSeed(seed, http.DetectContentType(data), bytes.NewReader(data))
		}
	}
	return accounts.PrepareProfileSeed(seed, "", nil)
}

func (p *providerHandler) login(ctx context.Context, w http.ResponseWriter, result accounts.OIDCReturn) error {
	c, err := p.store.Owner(ctx, result.Identity)
	create := errors.Is(err, accounts.ErrUnauthorized)
	if create {
		if !result.EmailVerified || !validEmail(result.Email) || !p.clock.Now().Before(result.Attempt.ExpiresAt) {
			return accounts.ErrUnauthorized
		}
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		c = accounts.Credential{Account: accounts.Account{ID: id, Email: result.Email}, EmailKey: emailKey(result.Email)}
	} else if err != nil {
		return err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	session, csrf, challenge := oauth2.GenerateVerifier(), oauth2.GenerateVerifier(), oauth2.GenerateVerifier()
	now := p.clock.Now().UTC()
	grant := accounts.Session{ID: id, CreatedAt: now, ExpiresAt: now.Add(p.SessionTTL), TokenHash: digest(session), CSRFHash: digest(csrf)}
	if create {
		var profile accounts.PreparedProfile
		if seed := result.ProfileSeed; seed != nil {
			var data []byte
			if seed.PictureURL != nil && p.opts.realm() {
				data = p.fetchAvatar(ctx, p.opts.Issuer, *seed.PictureURL)
			}
			profile = prepareProfile(*seed, data)
			if profile.FirstName != nil || profile.LastName != nil {
				profile.DisplayName = nil
			}
		}
		if !p.clock.Now().Before(result.Attempt.ExpiresAt) {
			return accounts.ErrUnauthorized
		}
		err = p.store.CreateIdentityWithSeed(ctx, c, result.Identity, result.Email, grant, profile, nil)
	} else {
		var pending bool
		h := digest(challenge)
		pending, err = p.store.LoginReturnIdentity(ctx, c, result.Identity, p.clock, &h, grant, result.Attempt.ExpiresAt)
		if err == nil && pending {
			providerJSON(w, 202, map[string]any{"kind": "login", "challenge": challenge, "expires_at": result.Attempt.ExpiresAt})
			return nil
		}
	}
	if err != nil {
		return fmt.Errorf("sign in identity: %w", err)
	}
	p.SetOwner(w, session, csrf)
	providerJSON(w, 200, map[string]any{"id": c.ID, "email": c.Email})
	return nil
}
