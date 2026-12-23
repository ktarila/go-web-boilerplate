-- Settings an admin has changed. One not here has its default, which is in the
-- code beside the module that uses it.

-- +goose Up
CREATE TABLE settings (
    key   text PRIMARY KEY,
    value jsonb NOT NULL
);
CREATE TRIGGER settings_audit AFTER INSERT OR UPDATE OR DELETE ON settings
    FOR EACH ROW EXECUTE FUNCTION app.audit('key');

-- +goose Down
DROP TABLE settings;
