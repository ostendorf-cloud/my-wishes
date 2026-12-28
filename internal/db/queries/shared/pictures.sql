-- SPDX-License-Identifier: Apache-2.0

-- name: LockAccountForPictures :one
SELECT (deleted_at IS NULL)::boolean AS active FROM accounts WHERE id = $1 FOR UPDATE;
