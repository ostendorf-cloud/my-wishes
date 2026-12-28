-- SPDX-License-Identifier: Apache-2.0

-- name: AccountImportComplete :one
SELECT EXISTS (SELECT 1 FROM account_imports WHERE name = 'owner_accounts');

-- name: RecordAccountImport :exec
INSERT INTO account_imports (id, name, created_at, updated_at)
VALUES (@id, 'owner_accounts', now(), now());

-- name: ConfirmedFactorSecrets :many
SELECT owner_id, secret_ciphertext FROM owner_totp
WHERE confirmed_at IS NOT NULL AND owner_id > @after_id
ORDER BY owner_id LIMIT @page_size;
