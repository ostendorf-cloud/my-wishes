-- SPDX-License-Identifier: Apache-2.0

-- name: ActiveKeyName :one
SELECT k.name FROM api_keys k JOIN accounts a ON a.id = k.account_id
WHERE k.id = @key_id AND k.account_id = @owner AND k.revoked_at IS NULL AND a.deleted_at IS NULL;

-- name: KeyOwnerHasPassword :one
SELECT (password_hash IS NOT NULL)::boolean AS has_password FROM accounts
WHERE id = $1 AND deleted_at IS NULL;
