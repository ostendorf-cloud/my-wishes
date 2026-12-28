-- SPDX-License-Identifier: Apache-2.0
-- sqlc input only. These columns belong to accounts-go v0.3.0.
CREATE TABLE accounts (id uuid NOT NULL, email text NOT NULL, email_key text NOT NULL,
    password_hash text, deleted_at timestamptz, updated_at timestamptz NOT NULL);
CREATE TABLE sessions (expires_at timestamptz NOT NULL, account_id uuid NOT NULL, revoked_at timestamptz, updated_at timestamptz NOT NULL);
CREATE TABLE totp_enrollments (id uuid NOT NULL, account_id uuid NOT NULL, confirmed_at timestamptz,
    key_version text NOT NULL, secret_ciphertext bytea NOT NULL, retired_at timestamptz, updated_at timestamptz NOT NULL);
CREATE TABLE totp_challenges (enrollment_id uuid NOT NULL);
CREATE TABLE totp_recovery_codes (enrollment_id uuid NOT NULL);
CREATE TABLE credential_authorizations (account_id uuid NOT NULL);
CREATE TABLE deletion_challenges (account_id uuid NOT NULL);
CREATE TABLE oidc_attempts (account_id uuid);
CREATE TABLE oidc_returns (account_id uuid, issuer text, subject text);
CREATE TABLE oidc_identities (account_id uuid NOT NULL, issuer text NOT NULL, subject text NOT NULL);
CREATE TABLE account_mail_tokens (account_id uuid NOT NULL);
CREATE TABLE passkey_ceremonies (account_id uuid);
CREATE TABLE api_keys (id uuid NOT NULL, account_id uuid NOT NULL, name text NOT NULL, revoked_at timestamptz);
