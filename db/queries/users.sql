-- name: GetUser :one
SELECT * FROM users WHERE id = @id;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = lower(@email::text);

-- name: ListUsers :many
SELECT sqlc.embed(u), count(*) OVER () AS total
FROM users u
WHERE (@search::text = '' OR position(lower(@search) IN lower(u.name || ' ' || u.email)) > 0)
  AND (@role::text = '' OR @role = ANY (u.roles))
  AND (sqlc.narg('active')::boolean IS NULL OR u.active = sqlc.narg('active'))
ORDER BY CASE WHEN @sort::text = 'name' THEN lower(u.name) END,
         CASE WHEN @sort = '-name' THEN lower(u.name) END DESC NULLS LAST,
         CASE WHEN @sort = 'state' THEN u.active END,
         CASE WHEN @sort = '-state' THEN u.active END DESC NULLS LAST,
         CASE WHEN @sort = 'signedIn' THEN u.last_sign_in_at END,
         CASE WHEN @sort = '-signedIn' THEN u.last_sign_in_at END DESC NULLS LAST,
         u.name, u.id
LIMIT @lim OFFSET @off;

-- name: InsertUser :exec
INSERT INTO users (id, email, name, roles, password_hash)
VALUES (@id, lower(@email::text), @name, @roles, @password_hash);

-- name: SetUserRoles :exec
UPDATE users SET roles = @roles, updated_at = now() WHERE id = @id;

-- name: SetUserName :exec
UPDATE users SET name = @name, updated_at = now() WHERE id = @id;

-- name: SetUserActive :exec
UPDATE users SET active = @active, updated_at = now() WHERE id = @id;

-- name: SetUserPassword :exec
UPDATE users SET password_hash = @password_hash::text, updated_at = now() WHERE id = @id;

-- name: SetUserSignedIn :exec
UPDATE users SET last_sign_in_at = now() WHERE id = @id;

-- name: LockAdmins :many
-- Every active admin, locked, so two admins cannot remove each other at once.
SELECT id FROM users WHERE active AND 'admin' = ANY (roles) ORDER BY id FOR UPDATE;
