-- SPDX-License-Identifier: Apache-2.0

DO $$
DECLARE
    blanks bigint;
BEGIN
    IF to_regclass('public.owner_identities') IS NULL THEN
        RETURN;
    END IF;
    IF to_regclass('public.account_imports') IS NOT NULL THEN
        IF EXISTS (SELECT 1 FROM public.account_imports WHERE name = 'owner_accounts') THEN
            RETURN;
        END IF;
    END IF;
    SELECT count(*) INTO blanks FROM public.owner_identities WHERE btrim(subject) = '';
    IF blanks > 0 THEN
        RAISE EXCEPTION 'cannot import accounts with % blank provider subject(s)', blanks;
    END IF;
END $$;
