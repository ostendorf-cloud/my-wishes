-- SPDX-License-Identifier: Apache-2.0

-- name: ConfirmedFactorSecrets :many
SELECT account_id, key_version, secret_ciphertext FROM totp_enrollments
WHERE confirmed_at IS NOT NULL AND retired_at IS NULL AND account_id > @after_id
ORDER BY account_id LIMIT @page_size;
