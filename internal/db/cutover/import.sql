-- SPDX-License-Identifier: Apache-2.0

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM accounts) OR EXISTS (SELECT 1 FROM sessions)
       OR EXISTS (SELECT 1 FROM api_keys) OR EXISTS (SELECT 1 FROM oidc_identities)
       OR EXISTS (SELECT 1 FROM totp_enrollments) OR EXISTS (SELECT 1 FROM totp_recovery_codes)
       OR EXISTS (SELECT 1 FROM oidc_attempts) OR EXISTS (SELECT 1 FROM oidc_returns)
       OR EXISTS (SELECT 1 FROM passkey_ceremonies) OR EXISTS (SELECT 1 FROM account_deletions)
       OR EXISTS (SELECT 1 FROM account_mail_tokens) OR EXISTS (SELECT 1 FROM credential_authorizations)
       OR EXISTS (SELECT 1 FROM passkey_credentials) OR EXISTS (SELECT 1 FROM account_profiles)
       OR EXISTS (SELECT 1 FROM deletion_challenges) OR EXISTS (SELECT 1 FROM totp_challenges)
       OR EXISTS (SELECT 1 FROM oidc_identity_emails) THEN
        RAISE EXCEPTION 'accounts data exists without import history';
    END IF;
END $$;

INSERT INTO accounts (id, email, email_key, password_hash, created_at, updated_at)
SELECT id, email, email_key, password_hash, created_at, updated_at FROM owners;

INSERT INTO oidc_identities (issuer, subject, account_id, created_at)
SELECT issuer, subject, owner_id, created_at FROM owner_identities;

INSERT INTO sessions (id, account_id, token_hash, csrf_hash, expires_at, created_at, updated_at)
SELECT id, owner_id, token_hash, csrf_hash, expires_at, created_at, updated_at FROM owner_sessions;

INSERT INTO api_keys (id, account_id, name, scope, token_hash, created_at, updated_at, last_used_at, revoked_at)
SELECT id, owner_id, name, scope, token_hash, created_at, updated_at, last_used_at, revoked_at FROM api_tokens;

INSERT INTO totp_enrollments (id, account_id, key_version, secret_ciphertext, pending_expires_at,
                              confirmed_at, last_used_step, failed_attempts, locked_until, created_at, updated_at)
SELECT id, owner_id, 'initial', secret_ciphertext, created_at + interval '10 minutes',
       confirmed_at, last_used_step, failed_attempts, locked_until, created_at, updated_at
FROM owner_totp WHERE confirmed_at IS NOT NULL;

INSERT INTO totp_recovery_codes (id, enrollment_id, code_hash, used_at, created_at, updated_at)
SELECT r.id, t.id, r.code_hash, r.used_at, r.created_at, r.updated_at
FROM owner_recovery_codes r JOIN totp_enrollments t ON t.account_id = r.owner_id;

DO $$
BEGIN
    IF (SELECT count(*) FROM accounts) <> (SELECT count(*) FROM owners)
       OR EXISTS (SELECT id, email, email_key, password_hash, created_at, updated_at FROM owners
                  EXCEPT SELECT id, email, email_key, password_hash, created_at, updated_at FROM accounts
                  WHERE email_verified_at IS NULL AND deleted_at IS NULL)
       OR (SELECT count(*) FROM oidc_identities) <> (SELECT count(*) FROM owner_identities)
       OR EXISTS (SELECT issuer, subject, owner_id, created_at FROM owner_identities
                  EXCEPT SELECT issuer, subject, account_id, created_at FROM oidc_identities)
       OR (SELECT count(*) FROM sessions) <> (SELECT count(*) FROM owner_sessions)
       OR EXISTS (SELECT id, owner_id, token_hash, csrf_hash, expires_at, created_at, updated_at FROM owner_sessions
                  EXCEPT SELECT id, account_id, token_hash, csrf_hash, expires_at, created_at, updated_at
                  FROM sessions WHERE revoked_at IS NULL)
       OR (SELECT count(*) FROM api_keys) <> (SELECT count(*) FROM api_tokens)
       OR EXISTS (SELECT id, owner_id, name, scope, token_hash, created_at, updated_at, last_used_at, revoked_at FROM api_tokens
                  EXCEPT SELECT id, account_id, name, scope, token_hash, created_at, updated_at, last_used_at, revoked_at
                  FROM api_keys WHERE expires_at IS NULL)
       OR (SELECT count(*) FROM totp_enrollments) <> (SELECT count(*) FROM owner_totp WHERE confirmed_at IS NOT NULL)
       OR EXISTS (SELECT id, owner_id, secret_ciphertext, confirmed_at, last_used_step, failed_attempts, locked_until,
                         created_at, updated_at FROM owner_totp WHERE confirmed_at IS NOT NULL
                  EXCEPT SELECT id, account_id, secret_ciphertext, confirmed_at, last_used_step, failed_attempts, locked_until,
                         created_at, updated_at FROM totp_enrollments WHERE key_version = 'initial' AND session_id IS NULL
                         AND retired_at IS NULL AND pending_expires_at = created_at + interval '10 minutes')
       OR (SELECT count(*) FROM totp_recovery_codes) <> (SELECT count(*) FROM owner_recovery_codes r
           JOIN owner_totp t USING (owner_id) WHERE t.confirmed_at IS NOT NULL)
       OR EXISTS (SELECT r.id, t.id, r.code_hash, r.used_at, r.created_at, r.updated_at
                  FROM owner_recovery_codes r JOIN owner_totp t USING (owner_id) WHERE t.confirmed_at IS NOT NULL
                  EXCEPT SELECT id, enrollment_id, code_hash, used_at, created_at, updated_at FROM totp_recovery_codes) THEN
        RAISE EXCEPTION 'account import does not match legacy data';
    END IF;
END $$;

ALTER TABLE mcp_refusals ADD CONSTRAINT mcp_refusals_key_fkey
    FOREIGN KEY (token_id) REFERENCES api_keys(id) ON DELETE SET NULL NOT VALID;
ALTER TABLE mcp_refusals VALIDATE CONSTRAINT mcp_refusals_key_fkey;
ALTER TABLE mcp_refusals DROP CONSTRAINT mcp_refusals_token_id_fkey;

CREATE FUNCTION public.project_owner() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    INSERT INTO public.owners (id, email, email_key, created_at, updated_at)
    VALUES (NEW.id, NEW.email, NEW.email_key, NEW.created_at, NEW.updated_at);
    RETURN NEW;
END $$;
CREATE TRIGGER project_owner AFTER INSERT ON public.accounts
FOR EACH ROW EXECUTE FUNCTION public.project_owner();
