-- The example feature: support tickets. A member opens one, an agent answers.
-- Delete this file and internal/tickets when you no longer need the example.

-- +goose Up
CREATE TABLE tickets (
    id           uuid PRIMARY KEY,
    number       bigint NOT NULL GENERATED ALWAYS AS IDENTITY UNIQUE, -- what people call it: #12
    title        text NOT NULL CHECK (title <> ''),
    body         text NOT NULL CHECK (body <> ''),
    priority     text NOT NULL CHECK (priority IN ('low', 'normal', 'high')),
    place        text NOT NULL CHECK (place IN ('open', 'answered', 'closed')), -- the workflow's
    author_id    uuid NOT NULL REFERENCES users (id),
    assignee_id  uuid REFERENCES users (id),
    announced_at timestamptz, -- when the agents were told; keeps the job safe to repeat
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX tickets_author_idx ON tickets (author_id, updated_at DESC);
CREATE INDEX tickets_place_idx ON tickets (place, updated_at DESC);
-- Every change goes to the audit log, and open pages hear of it.
CREATE TRIGGER tickets_audit AFTER INSERT OR UPDATE OR DELETE ON tickets
    FOR EACH ROW EXECUTE FUNCTION app.audit('id,created_at,updated_at,announced_at');

CREATE TABLE ticket_replies (
    id         uuid PRIMARY KEY,
    ticket_id  uuid NOT NULL REFERENCES tickets (id) ON DELETE CASCADE,
    author_id  uuid NOT NULL REFERENCES users (id),
    body       text NOT NULL CHECK (body <> ''),
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ticket_replies_ticket_idx ON ticket_replies (ticket_id, created_at);
CREATE TRIGGER ticket_replies_audit AFTER INSERT OR UPDATE OR DELETE ON ticket_replies
    FOR EACH ROW EXECUTE FUNCTION app.audit('created_at');

-- +goose Down
DROP TABLE ticket_replies, tickets;
