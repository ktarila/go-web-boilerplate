-- Uploaded files. The bytes are in the bucket under kind/id; this is what
-- they are and whose they are. A file is opened only through the module that
-- owns its kind, after that module's voter agrees.
--
-- No audit trigger: the module that attaches a file records that in its own,
-- audited, change.

-- +goose Up
CREATE TABLE files (
    id           uuid PRIMARY KEY,
    kind         text NOT NULL CHECK (kind ~ '^[a-z_]+$'), -- what it is for, such as cms_picture
    owner_id     uuid,                                     -- the record it belongs to; NULL until attached
    name         text NOT NULL,                            -- as the uploader called it
    content_type text NOT NULL,
    size         bigint NOT NULL CHECK (size > 0),
    uploaded_by  uuid REFERENCES users (id),               -- NULL from a command or a job
    created_at   timestamptz NOT NULL DEFAULT now(),
    attached_at  timestamptz
);
CREATE INDEX files_owner_idx ON files (kind, owner_id);
CREATE INDEX files_waiting_idx ON files (created_at) WHERE owner_id IS NULL;

-- +goose Down
DROP TABLE files;
