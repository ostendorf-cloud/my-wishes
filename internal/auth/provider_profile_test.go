// SPDX-License-Identifier: Apache-2.0

package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/ostendorf-cloud/accounts-go"

	"github.com/ostendorf-cloud/my-wishes/internal/picture"
	"github.com/ostendorf-cloud/my-wishes/internal/picture/picturetest"
)

type seedStore struct {
	accountBackend
	known   bool
	profile *accounts.PreparedProfile
}

func (s *seedStore) Owner(context.Context, accounts.Identity) (accounts.Credential, error) {
	if s.known {
		return accounts.Credential{}, nil
	}
	return accounts.Credential{}, accounts.ErrUnauthorized
}

func (s *seedStore) CreateIdentityWithSeed(_ context.Context, _ accounts.Credential, _ accounts.Identity, _ string, _ accounts.Session, p accounts.PreparedProfile, _ func(context.Context, pgx.Tx, accounts.Account) error) error {
	s.profile = &p
	return nil
}

func (s *seedStore) LoginReturnIdentity(context.Context, accounts.Credential, accounts.Identity, accounts.Clock, *[32]byte, accounts.Session, time.Time) (bool, error) {
	return false, nil
}

func TestProfileOnlyAtCreation(t *testing.T) {
	const issuer = "https://login.example.org/realms/demo"
	const pic = "https://login.example.org/photo"
	claims := idClaims{Issuer: issuer, optional: map[string]any{"given_name": " Ada ", "family_name": false, "name": "Ignored", "picture": pic}}
	result := accounts.OIDCReturn{Attempt: accounts.OIDCAttempt{Kind: "login", ExpiresAt: time.Now().Add(time.Minute)}, Identity: accounts.Identity{Issuer: issuer, Subject: "a"}, Email: "a@example.com", ProfileSeed: claims.seed()}
	store := new(seedStore)
	fetches := 0
	var data []byte
	p := providerHandler{oidcFlow: &oidcFlow{opts: OIDCOptions{Issuer: issuer}}, clock: accountClock(time.Now), store: store, fetchAvatar: func(_ context.Context, origin, raw string) []byte {
		if origin != issuer || raw != pic {
			t.Fatal("unexpected picture origin")
		}
		fetches++
		return data
	}}
	login := func() error { return p.login(t.Context(), httptest.NewRecorder(), result) }
	if !errors.Is(login(), accounts.ErrUnauthorized) {
		t.Fatal("accepted unverified email")
	}
	result.EmailVerified = true
	store.known = true
	if err := login(); err != nil || store.profile != nil || fetches != 0 {
		t.Fatal("seeded existing account")
	}
	store.known = false
	t.Run("busy decoder", func(t *testing.T) {
		release, err := picture.AcquireDecodeTurn(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(release)
		data = picturetest.PNG(2, 2)
		store.profile = nil
		if err := login(); err != nil {
			t.Fatal(err)
		}
		profile := store.profile
		if fetches != 1 || profile == nil || profile.FirstName == nil || *profile.FirstName != "Ada" || profile.PictureVersion != nil || len(profile.JPEG) != 0 {
			t.Fatal("expected only the name when the decoder is busy")
		}
	})
	fetches = 0
	for i, image := range [][]byte{picturetest.PNG(2, 2), picturetest.PNG(8193, 1), []byte("broken")} {
		data = image
		if err := login(); err != nil {
			t.Fatal(err)
		}
		profile := store.profile
		if profile == nil || profile.FirstName == nil || *profile.FirstName != "Ada" || profile.LastName != nil || profile.DisplayName != nil || fetches != i+1 {
			t.Fatal("incorrect profile")
		}
		if (profile.PictureVersion != nil) != (i == 0) || (http.DetectContentType(profile.JPEG) == "image/jpeg") != (i == 0) {
			t.Fatal("unexpected normalization")
		}
		release, ok := picture.TryAcquireDecodeTurn()
		if !ok {
			t.Fatal("profile import kept the decode turn")
		}
		release()
	}
}

func TestRealmDestinations(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		issuer string
		want   bool
	}{
		{"https://id.example.org/auth/realms/demo/", true},
		{"https://id.example.org/realms/demo", true},
		{"https://accounts.google.com", false},
		{"https://id.example.org/realms/demo/other", false},
		{"http://localhost/realms/demo", false},
		{"https://id.example.org/realms/demo?query", false},
		{"https://id.example.org/realms/%2e%2e", false},
	} {
		if (OIDCOptions{Issuer: tc.issuer}).realm() != tc.want {
			t.Error(tc.issuer)
		}
	}
}
