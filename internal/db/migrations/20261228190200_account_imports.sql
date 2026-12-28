-- SPDX-License-Identifier: Apache-2.0

-- +goose Up
CREATE TABLE public.account_imports (
    id uuid PRIMARY KEY,
    name text NOT NULL UNIQUE CHECK (name = 'owner_accounts'),
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL
);

-- +goose Down
LOCK TABLE public.account_imports IN ACCESS EXCLUSIVE MODE;
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM public.account_imports) THEN
        RAISE EXCEPTION 'cannot discard account import history';
    END IF;
END $$;
-- +goose StatementEnd
DROP TABLE public.account_imports;
