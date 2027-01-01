// SPDX-License-Identifier: Apache-2.0

package auth

import (
	"encoding/hex"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/ostendorf-cloud/accounts-go"
	"golang.org/x/oauth2"

	"github.com/ostendorf-cloud/my-wishes/internal/token"
)

func (p *providerHandler) failure(w http.ResponseWriter, r *http.Request, reason string, err error) {
	switch {
	case errors.Is(err, accounts.ErrUnauthorized):
		providerError(w, 401, "unauthorized")
	case errors.Is(err, accounts.ErrFreshAuthenticationRequired):
		providerError(w, 403, "fresh_authentication_required")
	case errors.Is(err, accounts.ErrConflict):
		providerError(w, 409, "conflict")
	case errors.Is(err, accounts.ErrForbidden):
		providerError(w, 403, "forbidden")
	case errors.Is(err, accounts.ErrInvalid):
		providerError(w, 400, "invalid")
	default:
		p.internal(w, r, reason, err)
	}
}

func (p *providerHandler) current(r *http.Request) (accounts.Credential, error) {
	h := cookieDigest(r, p.SessionName())
	if h == ([32]byte{}) {
		return accounts.Credential{}, accounts.ErrUnauthorized
	}
	c, csrf, err := p.store.Active(r.Context(), h, p.clock.Now())
	if err != nil {
		return accounts.Credential{}, err
	}
	if err = p.CheckCSRF(r, Session{CSRFHash: csrf[:]}); err != nil {
		return accounts.Credential{}, accounts.ErrForbidden
	}
	return c, nil
}

func (p *providerHandler) authorize(c accounts.Credential, in providerInput) (accounts.Authorization, error) {
	a := accounts.Authorization{MaxAge: 10 * time.Minute}
	if in.Password != "" && in.Challenge != "" || in.Code != "" && in.Recovery != "" {
		return a, accounts.ErrInvalid
	}
	if in.Password != "" {
		if c.PasswordHash == nil {
			return a, accounts.ErrUnauthorized
		}
		ok, err := VerifyPassword(*c.PasswordHash, in.Password)
		if err != nil || !ok {
			return a, accounts.ErrUnauthorized
		}
		a.Password = true
	}
	if in.Challenge != "" {
		if !token.Valid(in.Challenge, tokenBytes) {
			return a, accounts.ErrInvalid
		}
		h := digest(in.Challenge)
		a.Challenge = &h
	}
	if in.Code != "" || in.Recovery != "" {
		a.Factor = func(f accounts.SealedFactor, last int64, now time.Time) (int64, *[32]byte, error) {
			if f.Version != "initial" {
				return 0, nil, accounts.ErrForbidden
			}
			raw, err := p.box.Open(c.ID, f.Ciphertext)
			if err != nil {
				return 0, nil, err
			}
			defer clear(raw)
			if in.Recovery != "" {
				h := [32]byte(HashRecoveryCode(in.Recovery))
				return last, &h, nil
			}
			step, ok := MatchStep(raw, in.Code, now)
			if !ok || step <= last {
				return 0, nil, accounts.ErrUnauthorized
			}
			return step, nil, nil
		}
	}
	return a, nil
}

func (p *providerHandler) firstFactors() accounts.FirstFactors {
	return accounts.FirstFactors{Password: true, Issuers: func(time.Time) []string { return []string{p.opts.Issuer} }}
}

func (p *providerHandler) unlink(w http.ResponseWriter, r *http.Request, in providerInput) {
	if in.Provider != providerID || strings.TrimSpace(in.Subject) == "" {
		providerError(w, 400, "invalid")
		return
	}
	c, err := p.current(r)
	if err != nil {
		p.failure(w, r, "read session", err)
		return
	}
	proof, err := p.authorize(c, in)
	if err == nil {
		i := accounts.Identity{Issuer: p.opts.Issuer, Subject: in.Subject}
		err = p.store.UnlinkIdentity(r.Context(), c, cookieDigest(r, p.SessionName()), p.clock, i, p.firstFactors(), proof)
	}
	if err != nil {
		p.failure(w, r, "unlink identity", err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}

func (p *providerHandler) finishChange(w http.ResponseWriter, r *http.Request, v accounts.OIDCReturn, c accounts.Credential) {
	ctx := r.Context()
	a := v.Attempt
	challenge := oauth2.GenerateVerifier()
	out := map[string]any{"kind": a.Kind, "challenge": challenge, "expires_at": a.ExpiresAt}
	var err error
	switch a.Kind {
	case "credential":
		out["operation"] = v.Operation
		err = p.store.VerifyCredentialIdentity(ctx, c, p.clock, a, v.Identity, digest(challenge))
	case "deletion":
		err = p.store.VerifyDeletionIdentity(ctx, c, p.clock, a, v.Identity, digest(challenge))
	case "link":
		if !validEmail(v.Email) {
			providerError(w, 403, "oidc_refused")
			return
		}
		err = p.store.LinkIdentity(ctx, c, a, v.Identity, v.Email, p.clock)
		if err == nil {
			w.Header().Set("Cache-Control", "no-store")
			w.WriteHeader(http.StatusNoContent)
			return
		}
	default:
		err = accounts.ErrInvalid
	}
	if err != nil {
		p.failure(w, r, "finish identity change", err)
		return
	}
	providerJSON(w, 202, out)
}

func (p *providerHandler) methods(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	h := cookieDigest(r, p.SessionName())
	c, _, err := p.store.Active(ctx, h, p.clock.Now())
	if err != nil {
		p.failure(w, r, "read session", err)
		return
	}
	q := r.URL.Query()
	limit := int64(20)
	if q.Has("limit") {
		limit, err = strconv.ParseInt(q.Get("limit"), 10, 32)
	}
	cursor := q.Get("cursor")
	after, decodeErr := hex.DecodeString(cursor)
	if err != nil || limit < 1 || limit > 64 || decodeErr != nil || cursor != strings.ToLower(cursor) || len(after) != 0 && len(after) != 32 {
		providerError(w, 400, "invalid")
		return
	}
	m, err := p.store.SignInSnapshot(ctx, c.ID, h, p.clock, p.firstFactors(), int32(limit), after)
	if err != nil {
		p.failure(w, r, "list sign-in methods", err)
		return
	}
	items := make([]map[string]any, 0, len(m.Links))
	for _, link := range m.Links {
		item := map[string]any{"subject": link.Subject, "linked_at": link.LinkedAt, "removable": false}
		if link.Email != nil {
			item["email"] = *link.Email
		}
		if link.Issuer == p.opts.Issuer {
			item["provider"] = p.label()
			if dest, ok := p.service.ProviderAccountURL(link.Issuer); ok {
				item["account_url"] = dest
			}
			item["removable"] = m.Remains(true)
		}
		items = append(items, item)
	}
	providerJSON(w, 200, map[string]any{"password_set": m.PasswordSet, "totp_enabled": m.TOTPEnabled, "recovery_codes_remaining": m.RecoveryCodesRemaining, "identities": map[string]any{"items": items, "next_cursor": hex.EncodeToString(m.Next)}})
}
