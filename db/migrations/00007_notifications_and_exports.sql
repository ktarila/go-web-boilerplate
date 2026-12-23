-- What people are told in the app (the bell in the top bar), and the
-- spreadsheets they ask for. Both are announced to their owner alone.

-- +goose Up
CREATE TABLE notifications (
    id         uuid PRIMARY KEY,
    user_id    uuid NOT NULL REFERENCES users (id),
    kind       text NOT NULL,
    title      text NOT NULL,
    body       text NOT NULL DEFAULT '',
    link       text NOT NULL DEFAULT '', -- a path in the app, such as /app/tickets/…
    created_at timestamptz NOT NULL DEFAULT now(),
    read_at    timestamptz
);
CREATE INDEX notifications_user_idx ON notifications (user_id, created_at DESC);
CREATE TRIGGER notifications_live AFTER INSERT OR UPDATE ON notifications
    FOR EACH ROW EXECUTE FUNCTION app.announce_user();

-- Made in the background by a job, whose id the row shares. When it is done
-- the file is attached, and the link works until expires_at.
CREATE TABLE exports (
    id         uuid PRIMARY KEY,           -- the job's id
    user_id    uuid NOT NULL REFERENCES users (id),
    kind       text NOT NULL,              -- what is exported: tickets, users, audit-log
    filters    jsonb NOT NULL DEFAULT '{}',
    file_id    uuid REFERENCES files (id), -- null until done
    row_count  integer NOT NULL DEFAULT 0,
    expires_at timestamptz,                -- when the link stops working
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX exports_user_idx ON exports (user_id, created_at DESC);
CREATE TRIGGER exports_live AFTER INSERT OR UPDATE ON exports
    FOR EACH ROW EXECUTE FUNCTION app.announce_user();

-- +goose Down
DROP TABLE exports, notifications;
