-- name: GetSetting :one
SELECT value FROM settings WHERE key = @key;

-- name: ListSettings :many
SELECT * FROM settings;

-- name: SetSetting :exec
INSERT INTO settings (key, value) VALUES (@key, @value) ON CONFLICT (key) DO UPDATE SET value = excluded.value;

-- name: DeleteSetting :exec
DELETE FROM settings WHERE key = @key;
