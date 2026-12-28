-- SPDX-License-Identifier: Apache-2.0

-- name: DeleteExpiredSessions :exec
DELETE FROM sessions WHERE expires_at <= @now;
