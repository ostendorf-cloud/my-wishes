-- SPDX-License-Identifier: Apache-2.0
-- sqlc input only. These columns belong to accounts-go v0.3.0.
CREATE TABLE accounts (id uuid NOT NULL, email text NOT NULL, email_key text NOT NULL,
    password_hash text, deleted_at timestamptz, updated_at timestamptz NOT NULL);
CREATE TABLE sessions (id uuid NOT NULL, expires_at timestamptz NOT NULL, account_id uuid NOT NULL, revoked_at timestamptz, updated_at timestamptz NOT NULL);
CREATE TABLE totp_enrollments (session_id uuid, pending_expires_at timestamptz NOT NULL,
    failed_attempts integer NOT NULL, locked_until timestamptz, id uuid NOT NULL, account_id uuid NOT NULL, confirmed_at timestamptz,
    key_version text NOT NULL, secret_ciphertext bytea NOT NULL, retired_at timestamptz, updated_at timestamptz NOT NULL);
CREATE TABLE totp_challenges (enrollment_id uuid NOT NULL);
CREATE TABLE totp_recovery_codes (enrollment_id uuid NOT NULL);
CREATE TABLE credential_authorizations (account_id uuid NOT NULL, session_id uuid NOT NULL,
    stage text NOT NULL, key_version text, secret_ciphertext bytea, credential_digest bytea, verified boolean,
    updated_at timestamptz NOT NULL, expires_at timestamptz NOT NULL, failed_attempts integer NOT NULL, locked_until timestamptz);
CREATE TABLE deletion_challenges (session_id uuid, expires_at timestamptz NOT NULL, account_id uuid NOT NULL);
CREATE TABLE oidc_attempts (session_id uuid, expires_at timestamptz NOT NULL, account_id uuid);
CREATE TABLE oidc_returns (account_id uuid, issuer text, subject text);
CREATE TABLE oidc_identities (account_id uuid NOT NULL, issuer text NOT NULL, subject text NOT NULL);
CREATE TABLE account_mail_tokens (account_id uuid NOT NULL);
CREATE TABLE passkey_ceremonies (session_id uuid, expires_at timestamptz NOT NULL, account_id uuid);
CREATE TABLE api_keys (id uuid NOT NULL, account_id uuid NOT NULL, name text NOT NULL, revoked_at timestamptz);
