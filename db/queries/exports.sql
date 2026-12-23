-- name: InsertExport :exec
INSERT INTO exports (id, user_id, kind, filters) VALUES (@id, @user_id, @kind, @filters);

-- name: GetExport :one
SELECT * FROM exports WHERE id = @id;

-- name: FinishExport :exec
UPDATE exports SET file_id = @file_id, row_count = @row_count, expires_at = @expires_at WHERE id = @id;

-- The person's latest, with how the job making each is getting on.
-- name: ListExportsOfUser :many
SELECT e.id, e.kind, e.created_at, e.expires_at, e.row_count, e.file_id,
       coalesce(j.status, 'failed')::text AS status, coalesce(j.progress, 0)::int AS progress, coalesce(j.total, 0)::int AS total,
       coalesce(j.last_error, '')::text AS last_error, f.name AS file_name, f.size AS file_size
FROM exports e
LEFT JOIN jobs j ON j.id = e.id
LEFT JOIN files f ON f.id = e.file_id
WHERE e.user_id = @user_id AND e.kind = @kind
ORDER BY e.created_at DESC
LIMIT 10;

-- name: ListExpiredExports :many
SELECT id, file_id FROM exports WHERE expires_at IS NOT NULL AND expires_at < now();

-- name: DeleteExport :exec
DELETE FROM exports WHERE id = @id;

-- How many rows of the audit log a search finds.
-- name: CountAuditFor :one
SELECT count(*) FROM audit_log a
LEFT JOIN users u ON u.id = a.actor_id
LEFT JOIN users i ON i.id = a.impersonator_id
LEFT JOIN users s ON a.subject = 'users' AND s.id::text = a.subject_id
WHERE (@subject::text = '' OR a.subject = @subject) AND (@subject_id::text = '' OR a.subject_id = @subject_id)
  AND (sqlc.narg('from_time')::timestamptz IS NULL OR a.at >= sqlc.narg('from_time'))
  AND (sqlc.narg('to_time')::timestamptz IS NULL OR a.at < sqlc.narg('to_time'))
  AND (@search::text = '' OR concat_ws(' ', u.name, u.email, i.name, a.label, s.name, s.email, a.action, a.subject_id, a.ip) ILIKE '%' || @search || '%');

-- A batch of the audit log, newest first, from just before the last one read.
-- name: ExportAudit :many
SELECT a.id, a.at, a.source, a.ip, a.action, a.subject, a.subject_id, a.changes,
       coalesce(u.name, a.label)::text AS actor, coalesce(i.name, '')::text AS impersonator, coalesce(s.name, '')::text AS subject_name
FROM audit_log a
LEFT JOIN users u ON u.id = a.actor_id
LEFT JOIN users i ON i.id = a.impersonator_id
LEFT JOIN users s ON a.subject = 'users' AND s.id::text = a.subject_id
WHERE a.id < @before
  AND (@subject::text = '' OR a.subject = @subject) AND (@subject_id::text = '' OR a.subject_id = @subject_id)
  AND (sqlc.narg('from_time')::timestamptz IS NULL OR a.at >= sqlc.narg('from_time'))
  AND (sqlc.narg('to_time')::timestamptz IS NULL OR a.at < sqlc.narg('to_time'))
  AND (@search::text = '' OR concat_ws(' ', u.name, u.email, i.name, a.label, s.name, s.email, a.action, a.subject_id, a.ip) ILIKE '%' || @search || '%')
ORDER BY a.id DESC
LIMIT @lim;
