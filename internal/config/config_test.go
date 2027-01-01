// SPDX-License-Identifier: Apache-2.0

package config_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/ostendorf-cloud/my-wishes/internal/config"
)

func lookup(env map[string]string) config.Lookup {
	return func(name string) (string, bool) {
		v, ok := env[name]
		return v, ok
	}
}

//nolint:gosec // A made-up local address, not a credential.
const dsn = "postgres://u:p@localhost:5432/db?sslmode=disable"

// totpKey is the base64 of 32 bytes. A made-up key for tests.
//
//nolint:gosec // Not a credential.
const totpKey = "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8="

func TestLoad(t *testing.T) {
	t.Parallel()
	keyFile := filepath.Join(t.TempDir(), "key")
	if err := os.WriteFile(keyFile, []byte(totpKey+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	secretFile := filepath.Join(t.TempDir(), "dsn")
	if err := os.WriteFile(secretFile, []byte(dsn+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name    string
		env     map[string]string
		wantErr string
		check   func(*testing.T, config.Config)
	}{
		{
			name: "defaults",
			env:  map[string]string{"MY_WISHES_DATABASE_URL": dsn},
			check: func(t *testing.T, c config.Config) {
				t.Helper()
				if c.ListenAddr != ":8080" || c.MetricsAddr != ":9090" {
					t.Errorf("addresses = %q %q", c.ListenAddr, c.MetricsAddr)
				}
				if c.SessionTTL != 720*time.Hour || c.AuthAttempts != 10 || c.InsecureCookies {
					t.Errorf("auth defaults = %v %d %v", c.SessionTTL, c.AuthAttempts, c.InsecureCookies)
				}
				if c.SignupEnabled {
					t.Error("sign-up is open by default")
				}
				if c.GuestWrites != 30 || c.GuestWindow != 10*time.Minute {
					t.Errorf("guest defaults = %d %v", c.GuestWrites, c.GuestWindow)
				}
			},
		},
		{
			name: "sign-up opened",
			env:  map[string]string{"MY_WISHES_DATABASE_URL": dsn, "MY_WISHES_SIGNUP_ENABLED": "true"},
			check: func(t *testing.T, c config.Config) {
				t.Helper()
				if !c.SignupEnabled {
					t.Error("sign-up is closed")
				}
			},
		},
		{
			name:    "sign-up with another word",
			env:     map[string]string{"MY_WISHES_DATABASE_URL": dsn, "MY_WISHES_SIGNUP_ENABLED": "open"},
			wantErr: "MY_WISHES_SIGNUP_ENABLED: must be true or false",
		},
		{
			name:    "required value without a provider",
			env:     map[string]string{"MY_WISHES_DATABASE_URL": dsn, "MY_WISHES_OIDC_REQUIRED_VALUE": "Wishes"},
			wantErr: "MY_WISHES_OIDC_REQUIRED_VALUE: is set without a provider",
		},
		{
			name:    "required claim without a provider",
			env:     map[string]string{"MY_WISHES_DATABASE_URL": dsn, "MY_WISHES_OIDC_REQUIRED_CLAIM": "roles"},
			wantErr: "MY_WISHES_OIDC_REQUIRED_CLAIM: is set without a provider",
		},
		{
			name:    "guest writes out of range",
			env:     map[string]string{"MY_WISHES_DATABASE_URL": dsn, "MY_WISHES_GUEST_WRITES": "0"},
			wantErr: "GUEST_WRITES",
		},
		{
			name:    "guest window out of range",
			env:     map[string]string{"MY_WISHES_DATABASE_URL": dsn, "MY_WISHES_GUEST_WINDOW": "48h"},
			wantErr: "GUEST_WINDOW",
		},
		{
			name: "database url from a file",
			env:  map[string]string{"MY_WISHES_DATABASE_URL_FILE": secretFile},
			check: func(t *testing.T, c config.Config) {
				t.Helper()
				if c.DatabaseURL.Reveal() != dsn {
					t.Errorf("url = %q", c.DatabaseURL.Reveal())
				}
			},
		},
		{
			name:    "both url and file",
			env:     map[string]string{"MY_WISHES_DATABASE_URL": dsn, "MY_WISHES_DATABASE_URL_FILE": secretFile},
			wantErr: "not both",
		},
		{name: "missing url", env: map[string]string{}, wantErr: "MY_WISHES_DATABASE_URL: is required"},
		{
			name:    "the old name of a variable is not read",
			env:     map[string]string{"WISHLIST_DATABASE_URL": dsn}, // name-ok: the old name, which must not be read
			wantErr: "MY_WISHES_DATABASE_URL: is required",
		},
		{
			name:    "same address twice",
			env:     map[string]string{"MY_WISHES_DATABASE_URL": dsn, "MY_WISHES_LISTEN_ADDR": ":9", "MY_WISHES_METRICS_ADDR": ":9"},
			wantErr: "must differ",
		},
		{
			name:    "insecure cookies on a public origin",
			env:     map[string]string{"MY_WISHES_DATABASE_URL": dsn, "MY_WISHES_INSECURE_COOKIES": "true", "MY_WISHES_ALLOWED_ORIGINS": "https://app.my-wishes.de"},
			wantErr: "only allowed for localhost",
		},
		{
			name: "insecure cookies on localhost",
			env:  map[string]string{"MY_WISHES_DATABASE_URL": dsn, "MY_WISHES_INSECURE_COOKIES": "true", "MY_WISHES_ALLOWED_ORIGINS": "http://localhost:3000"},
			check: func(t *testing.T, c config.Config) {
				t.Helper()
				if !c.InsecureCookies {
					t.Error("insecure cookies not set")
				}
			},
		},
		{
			name:    "origin with a path",
			env:     map[string]string{"MY_WISHES_DATABASE_URL": dsn, "MY_WISHES_ALLOWED_ORIGINS": "https://app.my-wishes.de/app"},
			wantErr: "is not an origin",
		},
		{
			name:    "origin with the default port",
			env:     map[string]string{"MY_WISHES_DATABASE_URL": dsn, "MY_WISHES_ALLOWED_ORIGINS": "https://app.my-wishes.de:443"},
			wantErr: "default port",
		},
		{
			name:    "bad host",
			env:     map[string]string{"MY_WISHES_DATABASE_URL": dsn, "MY_WISHES_ALLOWED_HOSTS": "bad host"},
			wantErr: "is not a host name",
		},
		{
			name:    "bad duration",
			env:     map[string]string{"MY_WISHES_DATABASE_URL": dsn, "MY_WISHES_SESSION_TTL": "soon"},
			wantErr: "SESSION_TTL",
		},
		{
			name: "totp key",
			env:  map[string]string{"MY_WISHES_DATABASE_URL": dsn, "MY_WISHES_TOTP_KEY": totpKey},
			check: func(t *testing.T, c config.Config) {
				t.Helper()
				if got := c.TOTPKeyValue(); len(got) != 32 || got[31] != 31 {
					t.Errorf("key = %v", got)
				}
			},
		},
		{
			name: "totp key from a file",
			env:  map[string]string{"MY_WISHES_DATABASE_URL": dsn, "MY_WISHES_TOTP_KEY_FILE": keyFile},
			check: func(t *testing.T, c config.Config) {
				t.Helper()
				if len(c.TOTPKeyValue()) != 32 {
					t.Errorf("key = %v", c.TOTPKeyValue())
				}
			},
		},
		{
			name:    "totp key of the wrong length",
			env:     map[string]string{"MY_WISHES_DATABASE_URL": dsn, "MY_WISHES_TOTP_KEY": "c2hvcnQ="},
			wantErr: "TOTP_KEY: must be the standard base64 encoding of exactly 32 bytes",
		},
		{
			name:    "totp key that is not base64",
			env:     map[string]string{"MY_WISHES_DATABASE_URL": dsn, "MY_WISHES_TOTP_KEY": "not base64 at all!"},
			wantErr: "TOTP_KEY: must be",
		},
		{
			name:    "totp key and file",
			env:     map[string]string{"MY_WISHES_DATABASE_URL": dsn, "MY_WISHES_TOTP_KEY": totpKey, "MY_WISHES_TOTP_KEY_FILE": keyFile},
			wantErr: "set either MY_WISHES_TOTP_KEY or MY_WISHES_TOTP_KEY_FILE",
		},
		{
			name:    "bad log level",
			env:     map[string]string{"MY_WISHES_DATABASE_URL": dsn, "MY_WISHES_LOG_LEVEL": "loud"},
			wantErr: "LOG_LEVEL",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := config.Load(lookup(tt.env))
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %v, want it to contain %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			tt.check(t, got)
		})
	}
}

func TestSecretHidesItself(t *testing.T) {
	t.Parallel()
	s := config.Secret("hunter2")
	for _, got := range []string{s.String(), s.GoString()} {
		if strings.Contains(got, "hunter2") {
			t.Errorf("secret leaked: %q", got)
		}
	}
	if diff := cmp.Diff("hunter2", s.Reveal()); diff != "" {
		t.Errorf("Reveal mismatch (-want +got):\n%s", diff)
	}
}

func TestValidateServe(t *testing.T) {
	t.Parallel()
	cfg, err := config.Load(lookup(map[string]string{"MY_WISHES_DATABASE_URL": dsn}))
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.ValidateServe(); err == nil {
		t.Error("ValidateServe accepted a config without origins and hosts")
	}
}

func TestValidateServeNeedsTheTOTPKey(t *testing.T) {
	t.Parallel()
	env := map[string]string{
		"MY_WISHES_DATABASE_URL": dsn, "MY_WISHES_ALLOWED_ORIGINS": "https://app.my-wishes.de", "MY_WISHES_ALLOWED_HOSTS": "app.my-wishes.de",
	}
	cfg, err := config.Load(lookup(env))
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.ValidateServe(); err == nil || !strings.Contains(err.Error(), "MY_WISHES_TOTP_KEY: is required") {
		t.Errorf("ValidateServe without a key = %v", err)
	}
	env["MY_WISHES_TOTP_KEY"] = totpKey
	cfg, err = config.Load(lookup(env))
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.ValidateServe(); err != nil {
		t.Errorf("ValidateServe with a key = %v", err)
	}
}

func TestLoadDoesNotQuoteTheKey(t *testing.T) {
	t.Parallel()
	_, err := config.Load(lookup(map[string]string{"MY_WISHES_DATABASE_URL": dsn, "MY_WISHES_TOTP_KEY": "c2hvcnQ="}))
	if err == nil || strings.Contains(err.Error(), "c2hvcnQ=") {
		t.Errorf("error = %v", err)
	}
}

func TestLoadMetricsAddr(t *testing.T) {
	t.Parallel()
	got, err := config.LoadMetricsAddr(lookup(map[string]string{"MY_WISHES_METRICS_ADDR": ":9191"}))
	if err != nil || got != ":9191" {
		t.Fatalf("LoadMetricsAddr = %q, %v", got, err)
	}
	if _, err := config.LoadMetricsAddr(lookup(map[string]string{"MY_WISHES_METRICS_ADDR": "nope"})); err == nil {
		t.Error("accepted an address without a port")
	}
}

func objectStoreEnv(extra map[string]string) map[string]string {
	env := map[string]string{"MY_WISHES_DATABASE_URL": dsn}
	for k, v := range extra {
		env[k] = v
	}
	return env
}

func TestLoad_ObjectStoreIsOffByDefault(t *testing.T) {
	t.Parallel()
	cfg, err := config.Load(lookup(objectStoreEnv(nil)))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ObjectStore.Enabled() {
		t.Error("the object store is on without an endpoint")
	}
	// Without an endpoint the rest is not read: a half set store stays off.
	cfg, err = config.Load(lookup(objectStoreEnv(map[string]string{"MY_WISHES_OBJECT_STORE_BUCKET": "my-wishes"})))
	if err != nil || cfg.ObjectStore.Enabled() {
		t.Errorf("Load = %v, enabled %v", err, cfg.ObjectStore.Enabled())
	}
}

func TestLoad_ObjectStore(t *testing.T) {
	t.Parallel()
	keyFile := filepath.Join(t.TempDir(), "key")
	if err := os.WriteFile(keyFile, []byte("file-secret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	full := map[string]string{
		"MY_WISHES_OBJECT_STORE_ENDPOINT":   "http://seaweedfs:8333",
		"MY_WISHES_OBJECT_STORE_BUCKET":     "my-wishes",
		"MY_WISHES_OBJECT_STORE_ACCESS_KEY": "access",
		"MY_WISHES_OBJECT_STORE_SECRET_KEY": "secret",
	}
	cfg, err := config.Load(lookup(objectStoreEnv(full)))
	if err != nil {
		t.Fatal(err)
	}
	o := cfg.ObjectStore
	if !o.Enabled() || o.Region != "us-east-1" || o.Bucket != "my-wishes" || o.AccessKey.Reveal() != "access" || o.SecretKey.Reveal() != "secret" {
		t.Errorf("object store = %+v", o)
	}

	t.Run("keys from files", func(t *testing.T) {
		t.Parallel()
		env := objectStoreEnv(map[string]string{
			"MY_WISHES_OBJECT_STORE_ENDPOINT":        "https://s3.example.org",
			"MY_WISHES_OBJECT_STORE_REGION":          "eu-1",
			"MY_WISHES_OBJECT_STORE_BUCKET":          "my-wishes",
			"MY_WISHES_OBJECT_STORE_ACCESS_KEY_FILE": keyFile,
			"MY_WISHES_OBJECT_STORE_SECRET_KEY_FILE": keyFile,
		})
		cfg, err := config.Load(lookup(env))
		if err != nil {
			t.Fatal(err)
		}
		if cfg.ObjectStore.Region != "eu-1" || cfg.ObjectStore.SecretKey.Reveal() != "file-secret" {
			t.Errorf("object store = %+v", cfg.ObjectStore)
		}
	})
	t.Run("both key and file", func(t *testing.T) {
		t.Parallel()
		env := objectStoreEnv(full)
		env["MY_WISHES_OBJECT_STORE_SECRET_KEY_FILE"] = keyFile
		if _, err := config.Load(lookup(env)); err == nil || !strings.Contains(err.Error(), "not both") {
			t.Errorf("error = %v", err)
		}
	})
	t.Run("only the endpoint names every missing setting", func(t *testing.T) {
		t.Parallel()
		_, err := config.Load(lookup(objectStoreEnv(map[string]string{"MY_WISHES_OBJECT_STORE_ENDPOINT": "http://seaweedfs:8333"})))
		if err == nil {
			t.Fatal("Load accepted an endpoint without bucket and keys")
		}
		for _, name := range []string{"OBJECT_STORE_BUCKET", "OBJECT_STORE_ACCESS_KEY", "OBJECT_STORE_SECRET_KEY"} {
			if !strings.Contains(err.Error(), "MY_WISHES_"+name) {
				t.Errorf("error does not name %s: %v", name, err)
			}
		}
	})
	t.Run("bad endpoint", func(t *testing.T) {
		t.Parallel()
		for _, endpoint := range []string{"seaweedfs:8333", "ftp://seaweedfs", "http://user:pw@seaweedfs:8333", "http://seaweedfs?x=1"} {
			env := objectStoreEnv(full)
			env["MY_WISHES_OBJECT_STORE_ENDPOINT"] = endpoint
			_, err := config.Load(lookup(env))
			if err == nil || !strings.Contains(err.Error(), "OBJECT_STORE_ENDPOINT") {
				t.Errorf("endpoint %q: error = %v", endpoint, err)
			}
			if err != nil && strings.Contains(err.Error(), "pw@") {
				t.Errorf("error leaks the credentials of the endpoint: %v", err)
			}
		}
	})
}

func TestObjectStoreKeysNeverAppear(t *testing.T) {
	t.Parallel()
	env := objectStoreEnv(map[string]string{
		"MY_WISHES_OBJECT_STORE_ENDPOINT":   "http://seaweedfs:8333",
		"MY_WISHES_OBJECT_STORE_BUCKET":     "my-wishes",
		"MY_WISHES_OBJECT_STORE_ACCESS_KEY": "access-key-value",
		"MY_WISHES_OBJECT_STORE_SECRET_KEY": "secret-key-value",
	})
	cfg, err := config.Load(lookup(env))
	if err != nil {
		t.Fatal(err)
	}
	var logged bytes.Buffer
	slog.New(slog.NewJSONHandler(&logged, nil)).Info("config", "object_store", cfg.ObjectStore)
	encoded, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	outputs := map[string]string{
		"%v":   fmt.Sprintf("%v", cfg),
		"%+v":  fmt.Sprintf("%+v", cfg),
		"%#v":  fmt.Sprintf("%#v", cfg),
		"slog": logged.String(),
		"json": string(encoded),
	}
	for name, out := range outputs {
		for _, secret := range []string{"access-key-value", "secret-key-value"} {
			if strings.Contains(out, secret) {
				t.Errorf("%s output shows %q", name, secret)
			}
		}
	}
}

func TestLoadOIDC(t *testing.T) {
	t.Parallel()
	secretFile := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(secretFile, []byte("s3cret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	full := func(extra map[string]string) map[string]string {
		env := map[string]string{
			"MY_WISHES_DATABASE_URL":       dsn,
			"MY_WISHES_OIDC_ISSUER":        "https://id.example.com/realm",
			"MY_WISHES_OIDC_CLIENT_ID":     "my-wishes",
			"MY_WISHES_OIDC_CLIENT_SECRET": "s3cret",
			"MY_WISHES_OIDC_REDIRECT_URL":  "https://my-wishes.de/api/auth/oidc/callback",
		}
		for k, v := range extra {
			if v == "" {
				delete(env, k)
			} else {
				env[k] = v
			}
		}
		return env
	}
	for _, tc := range []struct{ host, icon, want string }{
		{"accounts.google.com", "", "google"}, {"login.microsoftonline.com", "", "microsoft"}, {"id.example", "", "oidc"}, {"id.example", "keycloak", "keycloak"}, {"accounts.google.com", "keycloak", ""}, {"login.microsoftonline.com", "keycloak", ""}, {"id.example", "google", ""}, {"", "keycloak", ""},
	} {
		env := full(map[string]string{"MY_WISHES_OIDC_ISSUER": "https://" + tc.host, "MY_WISHES_OIDC_ICON": tc.icon})
		if tc.host == "" {
			env = map[string]string{"MY_WISHES_DATABASE_URL": dsn, "MY_WISHES_OIDC_ICON": tc.icon}
		}
		cfg, err := config.Load(lookup(env))
		if (err != nil) != (tc.want == "") || err == nil && cfg.OIDC.Kind != tc.want {
			t.Errorf("issuer %q icon %q: kind %q error %v", tc.host, tc.icon, cfg.OIDC.Kind, err)
		}
	}
	tests := []struct {
		name    string
		env     map[string]string
		wantErr string
		check   func(*testing.T, config.OIDC)
	}{
		{
			name: "off by default",
			env:  map[string]string{"MY_WISHES_DATABASE_URL": dsn},
			check: func(t *testing.T, o config.OIDC) {
				t.Helper()
				if o.Enabled() {
					t.Error("OIDC is on without settings")
				}
			},
		},
		{
			name: "the name defaults to the host of the issuer",
			env:  full(nil),
			check: func(t *testing.T, o config.OIDC) {
				t.Helper()
				if !o.Enabled() || o.Name != "id.example.com" {
					t.Errorf("oidc = %+v", o)
				}
			},
		},
		{
			name: "a name is kept",
			env:  full(map[string]string{"MY_WISHES_OIDC_NAME": "Authentik"}),
			check: func(t *testing.T, o config.OIDC) {
				t.Helper()
				if o.Name != "Authentik" {
					t.Errorf("name = %q", o.Name)
				}
			},
		},
		{
			name: "the secret from a file",
			env:  full(map[string]string{"MY_WISHES_OIDC_CLIENT_SECRET": "", "MY_WISHES_OIDC_CLIENT_SECRET_FILE": secretFile}),
			check: func(t *testing.T, o config.OIDC) {
				t.Helper()
				if o.ClientSecret.Reveal() != "s3cret" {
					t.Error("the secret file was not read")
				}
			},
		},
		{
			name: "http for localhost",
			env: full(map[string]string{
				"MY_WISHES_OIDC_ISSUER":       "http://localhost:8081/realm",
				"MY_WISHES_OIDC_REDIRECT_URL": "http://localhost:3000/api/auth/oidc/callback",
			}),
			check: func(t *testing.T, o config.OIDC) {
				t.Helper()
				if !o.Enabled() {
					t.Error("OIDC is off")
				}
			},
		},
		{
			name: "no limit by default",
			env:  full(nil),
			check: func(t *testing.T, o config.OIDC) {
				t.Helper()
				if o.RequiredClaim != "" || o.RequiredValue != "" {
					t.Errorf("limit = %q %q, want none", o.RequiredClaim, o.RequiredValue)
				}
			},
		},
		{
			name: "required value in the claim groups",
			env:  full(map[string]string{"MY_WISHES_OIDC_REQUIRED_VALUE": "Wishes"}),
			check: func(t *testing.T, o config.OIDC) {
				t.Helper()
				if o.RequiredClaim != "groups" || o.RequiredValue != "Wishes" {
					t.Errorf("limit = %q %q", o.RequiredClaim, o.RequiredValue)
				}
			},
		},
		{
			name: "required value in another claim",
			env:  full(map[string]string{"MY_WISHES_OIDC_REQUIRED_VALUE": "Wishes", "MY_WISHES_OIDC_REQUIRED_CLAIM": "roles"}),
			check: func(t *testing.T, o config.OIDC) {
				t.Helper()
				if o.RequiredClaim != "roles" {
					t.Errorf("claim = %q", o.RequiredClaim)
				}
			},
		},
		{name: "claim without a value", env: full(map[string]string{"MY_WISHES_OIDC_REQUIRED_CLAIM": "roles"}), wantErr: "MY_WISHES_OIDC_REQUIRED_CLAIM: is set without OIDC_REQUIRED_VALUE"},
		{name: "no secret", env: full(map[string]string{"MY_WISHES_OIDC_CLIENT_SECRET": ""}), wantErr: "must be set together"},
		{name: "no issuer", env: full(map[string]string{"MY_WISHES_OIDC_ISSUER": ""}), wantErr: "must be set together"},
		{name: "no client id", env: full(map[string]string{"MY_WISHES_OIDC_CLIENT_ID": ""}), wantErr: "must be set together"},
		{name: "no redirect url", env: full(map[string]string{"MY_WISHES_OIDC_REDIRECT_URL": ""}), wantErr: "must be set together"},
		{
			name:    "a name alone",
			env:     map[string]string{"MY_WISHES_DATABASE_URL": dsn, "MY_WISHES_OIDC_NAME": "Authentik"},
			wantErr: "OIDC_NAME",
		},
		{name: "http issuer", env: full(map[string]string{"MY_WISHES_OIDC_ISSUER": "http://id.example.com"}), wantErr: "OIDC_ISSUER: must use https"},
		{name: "http redirect", env: full(map[string]string{"MY_WISHES_OIDC_REDIRECT_URL": "http://my-wishes.de/cb"}), wantErr: "OIDC_REDIRECT_URL: must use https"},
		{name: "relative issuer", env: full(map[string]string{"MY_WISHES_OIDC_ISSUER": "id.example.com"}), wantErr: "OIDC_ISSUER"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := config.Load(lookup(tt.env))
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %v, want it to contain %q", err, tt.wantErr)
				}
				if strings.Contains(err.Error(), "s3cret") {
					t.Error("the error shows the secret")
				}
				return
			}
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			tt.check(t, got.OIDC)
		})
	}
}

func TestOIDCSecretIsRedacted(t *testing.T) {
	t.Parallel()
	cfg, err := config.Load(lookup(map[string]string{
		"MY_WISHES_DATABASE_URL":       dsn,
		"MY_WISHES_OIDC_ISSUER":        "https://id.example.com",
		"MY_WISHES_OIDC_CLIENT_ID":     "my-wishes",
		"MY_WISHES_OIDC_CLIENT_SECRET": "s3cret",
		"MY_WISHES_OIDC_REDIRECT_URL":  "https://my-wishes.de/api/auth/oidc/callback",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprintf("%v %+v %#v", cfg.OIDC, cfg.OIDC, cfg.OIDC); strings.Contains(got, "s3cret") {
		t.Errorf("the secret leaked: %s", got)
	}
}

func TestSMTP(t *testing.T) {
	t.Parallel()
	env := map[string]string{"MY_WISHES_DATABASE_URL": dsn}
	load := func() config.SMTP {
		t.Helper()
		cfg, err := config.Load(lookup(env))
		if err != nil {
			t.Fatal(err)
		}
		return cfg.SMTP
	}
	if load().Host != "" {
		t.Fatal("mail enabled by default")
	}
	env["MY_WISHES_SMTP_HOST"] = "smtp.example.org"
	env["MY_WISHES_SMTP_FROM"] = "sender@example.org"
	if s := load(); s.From.Name != "My Wishes" || s.TLS != "starttls" || s.Port != 587 {
		t.Fatal("unexpected SMTP defaults")
	}
	for key, value := range map[string]string{"USER": "user", "PASSWORD": "pw", "PORT": "65536", "TLS": "off", "HOST": "bad host", "FROM": "a@example.org\r\nBcc: other@example.org"} {
		name := "MY_WISHES_SMTP_" + key
		old := env[name]
		env[name] = value
		if _, err := config.Load(lookup(env)); err == nil {
			t.Errorf("accepted invalid %s", key)
		}
		env[name] = old
	}
	env["MY_WISHES_SMTP_FROM"] = "Example <sender@example.org>"
	env["MY_WISHES_SMTP_USER"] = "user"
	path := filepath.Join(t.TempDir(), "password")
	if err := os.WriteFile(path, []byte("test-password\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	env["MY_WISHES_SMTP_PASSWORD_FILE"] = path
	if s := load(); s.From.Name != "Example" || s.Password.Reveal() != "test-password" || strings.Contains(fmt.Sprint(s), "test-password") {
		t.Fatal("sender or secret handling")
	}
	env["MY_WISHES_SMTP_PASSWORD"] = "duplicate"
	if _, err := config.Load(lookup(env)); err == nil {
		t.Fatal("accepted both password sources")
	}
}

func TestAPIURL(t *testing.T) {
	for raw, valid := range map[string]bool{"": true, "https://api.example.com": true, "http://localhost:8080": true, "http://api.example.com": false, "https://api.example.com/api": false, "https://app.example.com": false} {
		t.Run(raw, func(t *testing.T) {
			cfg, err := config.Load(lookup(map[string]string{"MY_WISHES_DATABASE_URL": dsn, "MY_WISHES_ALLOWED_ORIGINS": "https://app.example.com", "MY_WISHES_API_URL": raw}))
			if valid != (err == nil) || valid && cfg.APIURL != raw {
				t.Fatalf("APIURL=%q, error %v", cfg.APIURL, err)
			}
		})
	}
}
