-- Every transition made, of any workflow (internal/workflow). The person
-- acting comes from the transaction, as the audit log's does.

-- +goose Up
CREATE TABLE workflow_history (
    id              uuid PRIMARY KEY,
    workflow        text NOT NULL,
    subject_id      uuid NOT NULL,
    transition      text NOT NULL, -- '' for where it started
    from_place      text NOT NULL,
    to_place        text NOT NULL,
    reason          text NOT NULL DEFAULT '',
    actor_id        uuid DEFAULT app.current_actor_id(),
    impersonator_id uuid DEFAULT app.current_impersonator_id(),
    actor_label     text NOT NULL DEFAULT coalesce(app.current_actor_label(), ''),
    at              timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX workflow_history_subject_idx ON workflow_history (subject_id, at);
CREATE TRIGGER workflow_history_is_permanent BEFORE UPDATE OR DELETE OR TRUNCATE ON workflow_history
    FOR EACH STATEMENT EXECUTE FUNCTION app.refuse_change();

-- +goose Down
DROP TABLE workflow_history;
