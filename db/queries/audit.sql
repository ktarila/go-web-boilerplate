-- name: InsertAudit :exec
-- An event no trigger sees, such as signing in.
INSERT INTO audit_log (actor_id, impersonator_id, source, label, action, subject, subject_id, changes)
VALUES (app.current_actor_id(), app.current_impersonator_id(), app.current_actor_source(), coalesce(app.current_actor_label(), ''),
        @action, @subject, @subject_id, @changes);

-- name: SearchAudit :many
SELECT a.id, a.at, a.source, a.ip, a.action, a.subject, a.subject_id, a.changes,
       coalesce(u.name, a.label)::text AS actor, coalesce(i.name, '')::text AS impersonator, coalesce(s.name, '')::text AS subject_name,
       count(*) OVER () AS total
FROM audit_log a
LEFT JOIN users u ON u.id = a.actor_id
LEFT JOIN users i ON i.id = a.impersonator_id
LEFT JOIN users s ON a.subject = 'users' AND s.id::text = a.subject_id
WHERE (@subject::text = '' OR a.subject = @subject) AND (@subject_id::text = '' OR a.subject_id = @subject_id)
  AND (sqlc.narg('from_time')::timestamptz IS NULL OR a.at >= sqlc.narg('from_time'))
  AND (sqlc.narg('to_time')::timestamptz IS NULL OR a.at < sqlc.narg('to_time'))
  AND (@search::text = '' OR concat_ws(' ', u.name, u.email, i.name, a.label, s.name, s.email, a.action, a.subject_id, a.ip) ILIKE '%' || @search || '%')
ORDER BY CASE WHEN @sort::text = 'when' THEN a.id END,
         CASE WHEN @sort = '-when' THEN a.id END DESC NULLS LAST,
         CASE WHEN @sort = 'who' THEN lower(coalesce(i.name, u.name, a.label)) END,
         CASE WHEN @sort = '-who' THEN lower(coalesce(i.name, u.name, a.label)) END DESC NULLS LAST,
         CASE WHEN @sort = 'action' THEN a.action END,
         CASE WHEN @sort = '-action' THEN a.action END DESC NULLS LAST,
         a.id DESC
LIMIT @lim OFFSET @off;
