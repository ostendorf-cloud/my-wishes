-- SPDX-License-Identifier: Apache-2.0

DO $$
DECLARE
    kind "char";
    session_columns text[] := ARRAY['id','account_id','token_hash','csrf_hash','expires_at',
                                    'revoked_at','created_at','updated_at'];
    started boolean := false;
    other_versions boolean := false;
BEGIN
    SELECT relkind INTO kind FROM pg_class WHERE oid = to_regclass('public.sessions');
    IF to_regclass('public.accounts_go_version') IS NOT NULL THEN
        SELECT EXISTS (SELECT 1 FROM public.accounts_go_version
                       WHERE version_id = 20261227083824 AND is_applied),
               EXISTS (SELECT 1 FROM public.accounts_go_version WHERE version_id > 0)
          INTO started, other_versions;
    END IF;
    IF started THEN
        IF kind IS DISTINCT FROM 'r' OR to_regclass('public.accounts') IS NULL THEN
            RAISE EXCEPTION 'inconsistent accounts session history';
        END IF;
        LOCK TABLE public.sessions IN ACCESS SHARE MODE;
        -- A retry can start before or after accounts-go adds session usage.
        IF EXISTS (SELECT 1 FROM public.accounts_go_version
                   WHERE version_id = 20261229011000 AND is_applied) THEN
            session_columns := array_append(session_columns, 'last_used_at');
        END IF;
        IF (SELECT array_agg(attname::text ORDER BY attnum) FROM pg_attribute
            WHERE attrelid = 'public.sessions'::regclass AND attnum > 0 AND NOT attisdropped)
            IS DISTINCT FROM session_columns
           OR NOT EXISTS (SELECT 1 FROM pg_constraint
               WHERE conrelid = 'public.sessions'::regclass AND confrelid = 'public.accounts'::regclass
               AND contype = 'f' AND conkey = ARRAY[2]::smallint[] AND convalidated)
           OR NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid = 'public.sessions'::regclass
               AND contype = 'u' AND conkey = ARRAY[3]::smallint[]) THEN
            RAISE EXCEPTION 'unexpected accounts session table';
        END IF;
        RETURN;
    END IF;
    IF other_versions OR to_regclass('public.accounts') IS NOT NULL THEN
        RAISE EXCEPTION 'inconsistent accounts migration history';
    END IF;
    IF kind IS NULL THEN
        RETURN;
    END IF;
    IF kind <> 'v' THEN
        RAISE EXCEPTION 'unexpected sessions relation';
    END IF;
    LOCK TABLE public.sessions IN ACCESS EXCLUSIVE MODE;
    CREATE TEMP VIEW expected_owner_sessions AS
    SELECT id, token_hash, csrf_hash, owner_id, created_at, updated_at, expires_at
    FROM public.owner_sessions;
    IF pg_get_viewdef('public.sessions'::regclass) IS DISTINCT FROM
       pg_get_viewdef('pg_temp.expected_owner_sessions'::regclass)
       OR EXISTS (SELECT 1 FROM pg_trigger WHERE tgrelid = 'public.sessions'::regclass)
       OR EXISTS (SELECT 1 FROM pg_rewrite WHERE ev_class = 'public.sessions'::regclass AND rulename <> '_RETURN') THEN
        RAISE EXCEPTION 'expected the owner session compatibility view';
    END IF;
    DROP VIEW pg_temp.expected_owner_sessions;
    DROP VIEW public.sessions;
END $$;
