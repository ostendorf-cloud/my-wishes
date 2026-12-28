-- SPDX-License-Identifier: Apache-2.0

-- +goose Up
ALTER TABLE public.sessions RENAME TO owner_sessions;
ALTER TABLE public.owner_sessions RENAME CONSTRAINT sessions_pkey TO owner_sessions_pkey;
ALTER TABLE public.owner_sessions RENAME CONSTRAINT sessions_token_hash_key TO owner_sessions_token_hash_key;
ALTER TABLE public.owner_sessions RENAME CONSTRAINT sessions_owner_id_fkey TO owner_sessions_owner_id_fkey;
ALTER TABLE public.owner_sessions RENAME CONSTRAINT sessions_token_hash_check TO owner_sessions_token_hash_check;
ALTER TABLE public.owner_sessions RENAME CONSTRAINT sessions_csrf_hash_check TO owner_sessions_csrf_hash_check;

-- PostgreSQL 18 added names for NOT NULL constraints.
-- +goose StatementBegin
DO $$
BEGIN
    IF current_setting('server_version_num')::integer >= 180000 THEN
        ALTER TABLE public.owner_sessions RENAME CONSTRAINT sessions_id_not_null TO owner_sessions_id_not_null;
        ALTER TABLE public.owner_sessions RENAME CONSTRAINT sessions_token_hash_not_null TO owner_sessions_token_hash_not_null;
        ALTER TABLE public.owner_sessions RENAME CONSTRAINT sessions_csrf_hash_not_null TO owner_sessions_csrf_hash_not_null;
        ALTER TABLE public.owner_sessions RENAME CONSTRAINT sessions_owner_id_not_null TO owner_sessions_owner_id_not_null;
        ALTER TABLE public.owner_sessions RENAME CONSTRAINT sessions_created_at_not_null TO owner_sessions_created_at_not_null;
        ALTER TABLE public.owner_sessions RENAME CONSTRAINT sessions_updated_at_not_null TO owner_sessions_updated_at_not_null;
        ALTER TABLE public.owner_sessions RENAME CONSTRAINT sessions_expires_at_not_null TO owner_sessions_expires_at_not_null;
    END IF;
END $$;
-- +goose StatementEnd

ALTER INDEX public.sessions_owner_id_idx RENAME TO owner_sessions_owner_id_idx;
ALTER INDEX public.sessions_expires_at_idx RENAME TO owner_sessions_expires_at_idx;

-- The previous server still reads and writes these rows through the old name.
CREATE VIEW public.sessions AS
SELECT id, token_hash, csrf_hash, owner_id, created_at, updated_at, expires_at
FROM public.owner_sessions;

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
    LOCK TABLE public.sessions IN ACCESS EXCLUSIVE MODE;
    -- Let this PostgreSQL version render both definitions the same way.
    CREATE TEMP VIEW expected_owner_sessions AS
    SELECT id, token_hash, csrf_hash, owner_id, created_at, updated_at, expires_at
    FROM public.owner_sessions;

    IF pg_get_viewdef('public.sessions'::regclass) IS DISTINCT FROM
       pg_get_viewdef('pg_temp.expected_owner_sessions'::regclass) THEN
        RAISE EXCEPTION 'expected the owner session compatibility view';
    END IF;
    DROP VIEW pg_temp.expected_owner_sessions;
END $$;
-- +goose StatementEnd
DROP VIEW public.sessions;

ALTER TABLE public.owner_sessions RENAME TO sessions;
ALTER TABLE public.sessions RENAME CONSTRAINT owner_sessions_pkey TO sessions_pkey;
ALTER TABLE public.sessions RENAME CONSTRAINT owner_sessions_token_hash_key TO sessions_token_hash_key;
ALTER TABLE public.sessions RENAME CONSTRAINT owner_sessions_owner_id_fkey TO sessions_owner_id_fkey;
ALTER TABLE public.sessions RENAME CONSTRAINT owner_sessions_token_hash_check TO sessions_token_hash_check;
ALTER TABLE public.sessions RENAME CONSTRAINT owner_sessions_csrf_hash_check TO sessions_csrf_hash_check;

-- PostgreSQL 18 added names for NOT NULL constraints.
-- +goose StatementBegin
DO $$
BEGIN
    IF current_setting('server_version_num')::integer >= 180000 THEN
        ALTER TABLE public.sessions RENAME CONSTRAINT owner_sessions_id_not_null TO sessions_id_not_null;
        ALTER TABLE public.sessions RENAME CONSTRAINT owner_sessions_token_hash_not_null TO sessions_token_hash_not_null;
        ALTER TABLE public.sessions RENAME CONSTRAINT owner_sessions_csrf_hash_not_null TO sessions_csrf_hash_not_null;
        ALTER TABLE public.sessions RENAME CONSTRAINT owner_sessions_owner_id_not_null TO sessions_owner_id_not_null;
        ALTER TABLE public.sessions RENAME CONSTRAINT owner_sessions_created_at_not_null TO sessions_created_at_not_null;
        ALTER TABLE public.sessions RENAME CONSTRAINT owner_sessions_updated_at_not_null TO sessions_updated_at_not_null;
        ALTER TABLE public.sessions RENAME CONSTRAINT owner_sessions_expires_at_not_null TO sessions_expires_at_not_null;
    END IF;
END $$;
-- +goose StatementEnd

ALTER INDEX public.owner_sessions_owner_id_idx RENAME TO sessions_owner_id_idx;
ALTER INDEX public.owner_sessions_expires_at_idx RENAME TO sessions_expires_at_idx;
