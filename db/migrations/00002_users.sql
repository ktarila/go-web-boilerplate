-- People and their sessions.

-- +goose Up
CREATE TABLE users (
    id              uuid PRIMARY KEY,
    email           text NOT NULL UNIQUE CHECK (email = lower(email)),
    name            text NOT NULL CHECK (name <> ''),
    -- To add a role: a new migration that replaces this check, and internal/domain/roles.go.
    roles           text[] NOT NULL DEFAULT '{}' CONSTRAINT users_roles_known CHECK (roles <@ ARRAY['admin', 'editor', 'agent', 'member']),
    active          boolean NOT NULL DEFAULT true,
    password_hash   text, -- NULL until they set one
    last_sign_in_at timestamptz,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now()
);
CREATE TRIGGER users_audit AFTER INSERT OR UPDATE OR DELETE ON users
    FOR EACH ROW EXECUTE FUNCTION app.audit('id,created_at,updated_at,last_sign_in_at', 'password_hash');

-- One sign-in on one browser. An impersonation is a session of the person
-- being impersonated, opened from the admin's own session.
CREATE TABLE sessions (
    id              uuid PRIMARY KEY,
    user_id         uuid NOT NULL REFERENCES users (id),
    impersonator_id uuid REFERENCES users (id),
    parent_id       uuid REFERENCES sessions (id) ON DELETE SET NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    ended_at        timestamptz
);
CREATE INDEX sessions_user_idx ON sessions (user_id) WHERE ended_at IS NULL;
CREATE INDEX sessions_impersonations_idx ON sessions (created_at DESC) WHERE impersonator_id IS NOT NULL;
CREATE TRIGGER sessions_live AFTER INSERT OR UPDATE ON sessions
    FOR EACH ROW WHEN (NEW.impersonator_id IS NOT NULL) EXECUTE FUNCTION app.announce();

-- What a session's cookie holds, hashed. Each is used once, for the next.
CREATE TABLE refresh_tokens (
    hash       text PRIMARY KEY,
    session_id uuid NOT NULL REFERENCES sessions (id) ON DELETE CASCADE,
    expires_at timestamptz NOT NULL,
    used_at    timestamptz
);
CREATE INDEX refresh_tokens_session_idx ON refresh_tokens (session_id);

-- Emailed links that set a password, hashed.
CREATE TABLE password_links (
    hash       text PRIMARY KEY,
    user_id    uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    expires_at timestamptz NOT NULL
);
CREATE INDEX password_links_user_idx ON password_links (user_id);

-- +goose Down
DROP TABLE password_links, refresh_tokens, sessions, users;
