-- SPDX-License-Identifier: Apache-2.0

-- name: LockResetAccount :one
SELECT id, email, password_hash FROM accounts
WHERE email_key = $1 AND deleted_at IS NULL FOR UPDATE;

-- name: HasConfirmedFactor :one
SELECT EXISTS (SELECT 1 FROM totp_enrollments WHERE account_id = $1
               AND retired_at IS NULL AND confirmed_at IS NOT NULL);

-- name: ResetCredentials :exec
WITH ended AS (
    UPDATE sessions SET revoked_at = sqlc.arg(at_time)::timestamptz, updated_at = sqlc.arg(at_time)
    WHERE account_id = sqlc.arg(owner)::uuid AND revoked_at IS NULL
), proofs AS (
    DELETE FROM credential_authorizations WHERE account_id = sqlc.arg(owner)
), deletions AS (
    DELETE FROM deletion_challenges WHERE account_id = sqlc.arg(owner)
), attempts AS (
    DELETE FROM oidc_attempts WHERE account_id = sqlc.arg(owner)
), results AS (
    DELETE FROM oidc_returns r WHERE r.account_id = sqlc.arg(owner)
        OR EXISTS (SELECT 1 FROM oidc_identities i WHERE i.account_id = sqlc.arg(owner)
                   AND i.issuer = r.issuer AND i.subject = r.subject)
), mail AS (
    DELETE FROM account_mail_tokens WHERE account_id = sqlc.arg(owner)
), ceremonies AS (
    DELETE FROM passkey_ceremonies WHERE account_id = sqlc.arg(owner)
), factors AS (
    SELECT id FROM totp_enrollments WHERE account_id = sqlc.arg(owner)
), challenges AS (
    DELETE FROM totp_challenges WHERE enrollment_id IN (SELECT id FROM factors)
), codes AS (
    DELETE FROM totp_recovery_codes WHERE sqlc.arg(remove_factor)::boolean
        AND enrollment_id IN (SELECT id FROM factors)
), retired AS (
    UPDATE totp_enrollments SET retired_at = sqlc.arg(at_time), updated_at = sqlc.arg(at_time)
    WHERE account_id = sqlc.arg(owner) AND retired_at IS NULL
        AND (confirmed_at IS NULL OR sqlc.arg(remove_factor))
)
UPDATE accounts SET password_hash = sqlc.arg(hash)::text, updated_at = sqlc.arg(at_time)
WHERE accounts.id = sqlc.arg(owner);
