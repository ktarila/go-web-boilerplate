-- name: InsertEmail :exec
INSERT INTO emails (id, to_address, subject, text_body, html_body, view_body)
VALUES (@id, @to_address, @subject, @text_body, @html_body, @view_body);

-- name: ClaimEmail :one
-- The next email due, held for the sender. If the sender dies the hold runs
-- out and the email goes again, so one can, rarely, arrive twice.
UPDATE emails SET attempts = attempts + 1, run_after = now() + interval '5 minutes'
WHERE id = (
    SELECT e.id FROM emails e WHERE e.status = 'queued' AND e.run_after <= now()
    ORDER BY e.created_at FOR UPDATE SKIP LOCKED LIMIT 1
)
RETURNING *;

-- name: SetEmailSent :exec
UPDATE emails SET status = 'sent', sent_at = now(), text_body = '', html_body = '', last_error = '' WHERE id = @id;

-- name: FailEmail :exec
-- Tries again after 1, 4, 9 … minutes until max_attempts. The text is kept, for Retry.
UPDATE emails SET status = CASE WHEN attempts >= max_attempts THEN 'failed' ELSE 'queued' END,
                  run_after = now() + make_interval(mins => attempts * attempts), last_error = @last_error
WHERE id = @id;

-- name: RetryEmail :execrows
UPDATE emails SET status = 'queued', attempts = 0, run_after = now() WHERE id = @id AND status = 'failed';

-- name: ListEmails :many
-- Never the text: it can hold a live password link.
SELECT id, to_address, subject, status, attempts, max_attempts, last_error, created_at, sent_at, count(*) OVER () AS total
FROM emails
WHERE (@status::text = '' OR status = @status)
  AND (@search::text = '' OR to_address ILIKE '%' || @search || '%' OR subject ILIKE '%' || @search || '%' OR last_error ILIKE '%' || @search || '%')
ORDER BY CASE WHEN @sort::text = 'to' THEN to_address END,
         CASE WHEN @sort = '-to' THEN to_address END DESC NULLS LAST,
         CASE WHEN @sort = 'subject' THEN lower(subject) END,
         CASE WHEN @sort = '-subject' THEN lower(subject) END DESC NULLS LAST,
         CASE WHEN @sort = 'status' THEN status END,
         CASE WHEN @sort = '-status' THEN status END DESC NULLS LAST,
         CASE WHEN @sort = 'when' THEN coalesce(sent_at, created_at) END,
         CASE WHEN @sort = '-when' THEN coalesce(sent_at, created_at) END DESC NULLS LAST,
         created_at DESC, id
LIMIT @lim OFFSET @off;

-- name: GetEmail :one
-- With the copy kept for reading, never what is or was sent.
SELECT id, to_address, subject, status, attempts, max_attempts, last_error, created_at, sent_at, view_body
FROM emails WHERE id = @id;

-- name: DeleteOldEmails :execrows
DELETE FROM emails WHERE status <> 'queued' AND created_at < @before;

-- name: CountDueEmails :one
-- How many could be sent now, and how long the oldest has waited, for the metrics.
SELECT count(*) AS due, coalesce(extract(epoch FROM now() - min(run_after)), 0)::float8 AS oldest_seconds
FROM emails WHERE status = 'queued' AND run_after <= now();
