-- The public website: pages, and what every page shares (its links).
--
-- A page is edited as a draft and goes live only when published, so the
-- public never sees half-finished work. Each copy is one JSON document,
-- checked and cleaned by internal/cms before it is saved.

-- +goose Up
CREATE TABLE cms_pages (
    id              uuid PRIMARY KEY,
    -- '' is the home page; any other is one lowercase word or more, joined by dashes.
    slug            text NOT NULL UNIQUE CHECK (slug = '' OR slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    draft           jsonb NOT NULL,
    published       jsonb,
    -- The pictures the published copy shows.
    published_files uuid[] NOT NULL DEFAULT '{}',
    published_at    timestamptz,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    updated_by      uuid REFERENCES users (id)
);
CREATE TRIGGER cms_pages_audit AFTER INSERT OR UPDATE OR DELETE ON cms_pages
    FOR EACH ROW EXECUTE FUNCTION app.audit('updated_at,published_files');

-- One row: the header and footer links, and the footer's note.
CREATE TABLE cms_site (
    id         text PRIMARY KEY CHECK (id = 'site'),
    content    jsonb NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now(),
    updated_by uuid REFERENCES users (id)
);
CREATE TRIGGER cms_site_audit AFTER INSERT OR UPDATE OR DELETE ON cms_site
    FOR EACH ROW EXECUTE FUNCTION app.audit('updated_at');

-- +goose Down
DROP TABLE cms_site;
DROP TABLE cms_pages;
