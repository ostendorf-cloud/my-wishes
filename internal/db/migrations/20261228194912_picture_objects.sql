-- SPDX-License-Identifier: Apache-2.0

-- +goose Up
-- Keep the key across failed publication and removal. Existing pictures inherit
-- the wish UUID. Each subsequent upload reserves a new UUID before sending bytes.
CREATE TABLE picture_objects (
    id uuid PRIMARY KEY,
    owner_id uuid NOT NULL REFERENCES owners(id) ON DELETE CASCADE,
    image_key text NOT NULL UNIQUE CHECK (image_key <> ''),
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL
);
CREATE INDEX picture_objects_owner_idx ON picture_objects (owner_id);

INSERT INTO picture_objects (id, owner_id, image_key, created_at, updated_at)
SELECT w.id, l.owner_id, w.image_key, w.created_at, w.updated_at
FROM wishes w JOIN lists l ON l.id = w.list_id
WHERE w.image_key <> '';

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM picture_objects p WHERE NOT EXISTS
               (SELECT 1 FROM wishes w WHERE w.image_key = p.image_key)) THEN
        RAISE EXCEPTION 'picture objects still need removal';
    END IF;
END $$;
-- +goose StatementEnd
DROP TABLE picture_objects;
