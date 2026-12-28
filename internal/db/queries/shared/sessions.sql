-- SPDX-License-Identifier: Apache-2.0

-- Match accounts-go PruneAuthorizations. Failed attempts carry over to the
-- next setup even when the previous setup secret has expired.
-- name: PruneSessionAuthorizations :exec
WITH retained AS (
    UPDATE credential_authorizations
    SET stage = 'throttle', key_version = NULL, secret_ciphertext = NULL,
        credential_digest = NULL, verified = NULL, updated_at = @now
    WHERE expires_at <= @now AND key_version IS NOT NULL AND failed_attempts > 0
      AND (locked_until IS NULL OR locked_until > @now)
)
DELETE FROM credential_authorizations AS expired
WHERE expired.expires_at <= @now AND (failed_attempts = 0 OR locked_until <= @now);

-- Pruning above can turn an expired setup into a throttle in the same pass.
-- Only an active lock needs to outlive its session.
-- name: PruneSessionThrottles :exec
DELETE FROM credential_authorizations AS a
USING sessions AS s
WHERE a.session_id = s.id AND s.expires_at <= @now
  AND a.stage = 'throttle' AND (a.locked_until IS NULL OR a.locked_until <= @now);

-- name: PruneSessionChallenges :exec
WITH attempts AS (
    DELETE FROM oidc_attempts WHERE oidc_attempts.expires_at <= @now
), ceremonies AS (
    DELETE FROM passkey_ceremonies WHERE passkey_ceremonies.expires_at <= @now
)
DELETE FROM deletion_challenges WHERE deletion_challenges.expires_at <= @now;

-- name: PruneSessionEnrollments :exec
WITH detached AS (
    UPDATE totp_enrollments AS factor
    SET session_id = NULL, updated_at = @now
    FROM sessions AS s
    WHERE factor.session_id = s.id AND s.expires_at <= @now
      AND (factor.confirmed_at IS NOT NULL OR factor.retired_at IS NOT NULL)
)
DELETE FROM totp_enrollments AS pending
WHERE pending.confirmed_at IS NULL AND pending.retired_at IS NULL
  AND pending.pending_expires_at <= @now AND (failed_attempts = 0 OR locked_until <= @now);

-- name: DeleteExpiredSessions :exec
DELETE FROM sessions AS s
WHERE s.expires_at <= @now
  AND NOT EXISTS (SELECT 1 FROM credential_authorizations WHERE session_id = s.id)
  AND NOT EXISTS (SELECT 1 FROM totp_enrollments WHERE session_id = s.id)
  AND NOT EXISTS (SELECT 1 FROM deletion_challenges WHERE session_id = s.id)
  AND NOT EXISTS (SELECT 1 FROM oidc_attempts WHERE session_id = s.id)
  AND NOT EXISTS (SELECT 1 FROM passkey_ceremonies WHERE session_id = s.id);
