-- name: GetLiveSession :one
-- A session as it stands now. No row means it is over: signed out, the person
-- deactivated, or, when impersonating, the admin signed out, deactivated or no
-- longer an admin.
SELECT s.id, s.user_id, s.impersonator_id, s.parent_id, u.name, u.email, u.roles,
       coalesce(i.name, '')::text AS impersonator_name
FROM sessions s
JOIN users u ON u.id = s.user_id AND u.active
LEFT JOIN users i ON i.id = s.impersonator_id
LEFT JOIN sessions p ON p.id = s.parent_id
WHERE s.id = @id AND s.ended_at IS NULL
  AND (s.impersonator_id IS NULL OR (i.active AND 'admin' = ANY (i.roles) AND p.id IS NOT NULL AND p.ended_at IS NULL));

-- name: InsertSession :exec
INSERT INTO sessions (id, user_id, impersonator_id, parent_id)
VALUES (@id, @user_id, @impersonator_id, @parent_id);

-- name: EndSession :exec
-- With any impersonation opened from it.
UPDATE sessions SET ended_at = now() WHERE ended_at IS NULL AND (id = @id::uuid OR parent_id = @id::uuid);

-- name: EndUserSessions :exec
-- All of a person's sessions but one ('' ends every one), and impersonations opened from them.
UPDATE sessions SET ended_at = now()
WHERE ended_at IS NULL AND id::text <> @keep::text
  AND (user_id = @user_id::uuid OR parent_id IN (SELECT p.id FROM sessions p WHERE p.user_id = @user_id::uuid));

-- name: InsertRefreshToken :exec
INSERT INTO refresh_tokens (hash, session_id, expires_at) VALUES (@hash, @session_id, @expires_at);

-- name: LockRefreshToken :one
SELECT session_id, (expires_at <= now())::boolean AS expired,
       -- A moment's grace: two quick reloads can send the same cookie twice.
       (used_at IS NOT NULL AND used_at < now() - make_interval(secs => @grace_seconds::integer))::boolean AS replayed
FROM refresh_tokens WHERE hash = @hash FOR UPDATE;

-- name: UseRefreshToken :exec
UPDATE refresh_tokens SET used_at = coalesce(used_at, now()) WHERE hash = @hash;

-- name: ListImpersonations :many
SELECT s.id, s.created_at, s.ended_at, i.name AS impersonator, u.name AS person, u.id AS person_id, count(*) OVER () AS total
FROM sessions s
JOIN users i ON i.id = s.impersonator_id
JOIN users u ON u.id = s.user_id
ORDER BY CASE WHEN @sort::text = 'admin' THEN i.name END,
         CASE WHEN @sort = '-admin' THEN i.name END DESC NULLS LAST,
         CASE WHEN @sort = 'person' THEN u.name END,
         CASE WHEN @sort = '-person' THEN u.name END DESC NULLS LAST,
         CASE WHEN @sort = 'started' THEN s.created_at END,
         CASE WHEN @sort = '-started' THEN s.created_at END DESC NULLS LAST,
         CASE WHEN @sort = 'ended' THEN s.ended_at END,
         CASE WHEN @sort = '-ended' THEN s.ended_at END DESC NULLS LAST,
         s.created_at DESC, s.id
LIMIT @lim OFFSET @off;

-- name: InsertPasswordLink :exec
INSERT INTO password_links (hash, user_id, expires_at) VALUES (@hash, @user_id, @expires_at);

-- name: GetPasswordLink :one
SELECT l.user_id FROM password_links l JOIN users u ON u.id = l.user_id AND u.active
WHERE l.hash = @hash AND l.expires_at > now();

-- name: DeletePasswordLink :execrows
DELETE FROM password_links WHERE hash = @hash AND expires_at > now();

-- name: DeleteUserPasswordLinks :exec
DELETE FROM password_links WHERE user_id = @user_id;

-- name: DeleteOldSignIns :execrows
-- Refresh tokens and password links long past use. Impersonations stay for good.
WITH t AS (DELETE FROM refresh_tokens WHERE expires_at < now() - interval '1 day' RETURNING 1),
     l AS (DELETE FROM password_links WHERE expires_at < now() RETURNING 1)
DELETE FROM sessions s
WHERE s.impersonator_id IS NULL AND s.created_at < now() - interval '1 day'
  AND NOT EXISTS (SELECT 1 FROM refresh_tokens r WHERE r.session_id = s.id AND r.expires_at >= now() - interval '1 day')
  AND NOT EXISTS (SELECT 1 FROM sessions c WHERE c.parent_id = s.id AND c.ended_at IS NULL);

-- name: EndAbandonedImpersonations :exec
-- One whose cookie has expired is over, though nobody pressed Stop.
UPDATE sessions s SET ended_at = now()
WHERE s.impersonator_id IS NOT NULL AND s.ended_at IS NULL
  AND NOT EXISTS (SELECT 1 FROM refresh_tokens r WHERE r.session_id = s.id AND r.expires_at > now());
