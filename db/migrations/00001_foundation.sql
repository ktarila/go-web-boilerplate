-- What every other table leans on: who is making a change, the audit log and
-- live updates. All three are the database's work, so no code path can forget them.

-- +goose Up
CREATE SCHEMA app;

-- internal/postgres sets these at the start of every write transaction.

-- The account acting, or NULL for a command or a background job.
CREATE FUNCTION app.current_actor_id() RETURNS uuid
    LANGUAGE sql STABLE PARALLEL SAFE
    RETURN nullif(pg_catalog.current_setting('app.actor_id', true), '')::uuid;

-- The admin behind the account, while impersonating.
CREATE FUNCTION app.current_impersonator_id() RETURNS uuid
    LANGUAGE sql STABLE PARALLEL SAFE
    RETURN nullif(pg_catalog.current_setting('app.impersonator_id', true), '')::uuid;

-- web, cli, job or visitor.
CREATE FUNCTION app.current_actor_source() RETURNS text
    LANGUAGE sql STABLE PARALLEL SAFE
    RETURN nullif(pg_catalog.current_setting('app.actor_source', true), '');

-- Which person or job, when there is no account: the operating-system user of
-- a command, or the kind of a job.
CREATE FUNCTION app.current_actor_label() RETURNS text
    LANGUAGE sql STABLE PARALLEL SAFE
    RETURN nullif(pg_catalog.current_setting('app.actor_label', true), '');

-- The caller's address on a web request, or NULL for a command or a job.
CREATE FUNCTION app.current_ip() RETURNS text
    LANGUAGE sql STABLE PARALLEL SAFE
    RETURN nullif(pg_catalog.current_setting('app.ip', true), '');

CREATE TABLE audit_log (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    at              timestamptz NOT NULL DEFAULT clock_timestamp(),
    actor_id        uuid,
    impersonator_id uuid,
    source          text NOT NULL,              -- web, cli, job, visitor or database
    label           text NOT NULL DEFAULT '',   -- the actor, when it is not a user
    action          text NOT NULL,              -- created, changed, deleted, or an event such as "signed in"
    subject         text NOT NULL,              -- the table
    subject_id      text NOT NULL,
    changes         jsonb NOT NULL DEFAULT '{}', -- {"column": [before, after]}
    ip              text NOT NULL DEFAULT coalesce(app.current_ip(), '')
);
CREATE INDEX audit_log_subject_idx ON audit_log (subject, subject_id, id DESC);
CREATE INDEX audit_log_at_idx ON audit_log (at);

-- +goose StatementBegin
CREATE FUNCTION app.refuse_change() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION '% cannot be changed', TG_TABLE_NAME;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER audit_log_is_permanent BEFORE UPDATE OR DELETE OR TRUNCATE ON audit_log
    FOR EACH STATEMENT EXECUTE FUNCTION app.refuse_change();

-- Tells open browsers that something changed: the table and the row, never
-- the data. Sent when the transaction commits, and not at all if it fails.
-- +goose StatementBegin
CREATE FUNCTION app.announce() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    r jsonb := coalesce(to_jsonb(NEW), to_jsonb(OLD));
BEGIN
    PERFORM pg_notify('live', json_build_object('topic', TG_TABLE_NAME, 'id', coalesce(r ->> 'id', r ->> 'key', ''))::text);
    RETURN NULL;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER audit_log_live AFTER INSERT ON audit_log FOR EACH ROW EXECUTE FUNCTION app.announce();

-- The same for a row that belongs to one person, who alone is told.
-- +goose StatementBegin
CREATE FUNCTION app.announce_user() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    PERFORM pg_notify('live', json_build_object('topic', TG_TABLE_NAME, 'id', NEW.user_id)::text);
    RETURN NULL;
END;
$$;
-- +goose StatementEnd

-- Records a change, and announces it. First argument: columns to ignore.
-- Second: columns whose change is recorded without the values.
-- +goose StatementBegin
CREATE FUNCTION app.audit() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    before  jsonb := coalesce(to_jsonb(OLD), '{}');
    after   jsonb := coalesce(to_jsonb(NEW), '{}');
    ignored text[] := coalesce(string_to_array(TG_ARGV[0], ','), '{}');
    hidden  text[] := coalesce(string_to_array(TG_ARGV[1], ','), '{}');
    changes jsonb := '{}';
    k       text;
BEGIN
    FOR k IN SELECT jsonb_object_keys(before || after) LOOP
        CONTINUE WHEN k = ANY (ignored) OR (before -> k) IS NOT DISTINCT FROM (after -> k);
        CONTINUE WHEN TG_OP = 'INSERT' AND after -> k = 'null';
        changes := changes || jsonb_build_object(k, CASE WHEN k = ANY (hidden) THEN '["(hidden)", "(hidden)"]'::jsonb
                                                         ELSE jsonb_build_array(before -> k, after -> k) END);
    END LOOP;
    IF TG_OP = 'UPDATE' AND changes = '{}' THEN
        RETURN NULL;
    END IF;

    INSERT INTO public.audit_log (actor_id, impersonator_id, source, label, action, subject, subject_id, changes)
    VALUES (app.current_actor_id(), app.current_impersonator_id(), coalesce(app.current_actor_source(), 'database'),
            coalesce(app.current_actor_label(), CASE WHEN app.current_actor_source() IS NULL THEN session_user::text END, ''),
            CASE TG_OP WHEN 'INSERT' THEN 'created' WHEN 'UPDATE' THEN 'changed' ELSE 'deleted' END,
            TG_TABLE_NAME, coalesce(after ->> 'id', after ->> 'key', before ->> 'id', before ->> 'key'), changes);
    PERFORM pg_notify('live', json_build_object('topic', TG_TABLE_NAME, 'id',
            coalesce(after ->> 'id', after ->> 'key', before ->> 'id', before ->> 'key'))::text);
    RETURN NULL;
END;
$$;
-- +goose StatementEnd

-- +goose Down
DROP TABLE audit_log;
DROP SCHEMA app CASCADE;
