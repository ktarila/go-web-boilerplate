-- Work saved with the change that asked for it, and done by a worker.

-- +goose Up
CREATE TABLE jobs (
    id           uuid PRIMARY KEY,
    kind         text NOT NULL,
    payload      jsonb NOT NULL DEFAULT '{}',
    status       text NOT NULL DEFAULT 'queued' CHECK (status IN ('queued', 'running', 'succeeded', 'failed')),
    progress     integer NOT NULL DEFAULT 0,
    total        integer NOT NULL DEFAULT 0,
    attempts     integer NOT NULL DEFAULT 0,
    max_attempts integer NOT NULL DEFAULT 5,
    run_after    timestamptz NOT NULL DEFAULT now(),
    locked_at    timestamptz,
    note         text NOT NULL DEFAULT '', -- what it did, in words
    last_error   text NOT NULL DEFAULT '',
    created_at   timestamptz NOT NULL DEFAULT now(),
    finished_at  timestamptz
);
CREATE INDEX jobs_due_idx ON jobs (run_after) WHERE status IN ('queued', 'running');
CREATE INDEX jobs_created_idx ON jobs (created_at DESC);
CREATE TRIGGER jobs_live AFTER INSERT OR UPDATE OR DELETE ON jobs FOR EACH ROW EXECUTE FUNCTION app.announce();

CREATE TABLE emails (
    id           uuid PRIMARY KEY,
    to_address   text NOT NULL,
    subject      text NOT NULL,
    text_body    text NOT NULL, -- emptied once sent: it may hold a live password link
    html_body    text NOT NULL,
    view_body    text NOT NULL DEFAULT '', -- a copy to read later, without private links
    status       text NOT NULL DEFAULT 'queued' CHECK (status IN ('queued', 'sent', 'failed')),
    attempts     integer NOT NULL DEFAULT 0,
    max_attempts integer NOT NULL DEFAULT 5,
    run_after    timestamptz NOT NULL DEFAULT now(),
    last_error   text NOT NULL DEFAULT '',
    created_at   timestamptz NOT NULL DEFAULT now(),
    sent_at      timestamptz
);
CREATE INDEX emails_due_idx ON emails (run_after) WHERE status = 'queued';
CREATE INDEX emails_created_idx ON emails (created_at DESC);
CREATE TRIGGER emails_live AFTER INSERT OR UPDATE OR DELETE ON emails FOR EACH ROW EXECUTE FUNCTION app.announce();

-- +goose Down
DROP TABLE emails, jobs;
