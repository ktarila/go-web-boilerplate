-- name: InsertJob :exec
INSERT INTO jobs (id, kind, payload) VALUES (@id, @kind, @payload);

-- name: ScheduleJob :execrows
-- Queues a kind of job unless one was queued since then.
INSERT INTO jobs (id, kind)
SELECT @id, @kind WHERE NOT EXISTS (SELECT 1 FROM jobs j WHERE j.kind = @kind AND j.created_at >= @since);

-- name: LockSchedule :exec
-- Two servers take turns to schedule.
SELECT pg_advisory_xact_lock(hashtext('jobs.schedule'));

-- name: ClaimJob :one
-- The next job due. One running for too long is taken to have lost its worker.
UPDATE jobs SET status = 'running', locked_at = now(), attempts = attempts + 1
WHERE id = (
    SELECT j.id FROM jobs j
    WHERE (j.status = 'queued' AND j.run_after <= now())
       OR (j.status = 'running' AND j.locked_at < now() - make_interval(secs => @stale_seconds::integer))
    ORDER BY j.created_at
    FOR UPDATE SKIP LOCKED
    LIMIT 1
)
RETURNING *;

-- name: SetJobProgress :exec
-- Also proves the worker is alive.
UPDATE jobs SET progress = @progress, total = @total, locked_at = now() WHERE id = @id;

-- name: FinishJob :exec
UPDATE jobs SET status = 'succeeded', finished_at = now(), locked_at = NULL, last_error = '', note = @note WHERE id = @id;

-- name: FailJob :exec
-- Tries again after a while (10 s, 40 s, 90 s …) until max_attempts.
UPDATE jobs SET status = CASE WHEN attempts >= max_attempts THEN 'failed' ELSE 'queued' END,
                finished_at = CASE WHEN attempts >= max_attempts THEN now() END,
                run_after = now() + make_interval(secs => 10 * attempts * attempts), locked_at = NULL, last_error = @last_error
WHERE id = @id;

-- name: RetryJob :execrows
UPDATE jobs SET status = 'queued', attempts = 0, run_after = now(), finished_at = NULL WHERE id = @id AND status = 'failed';

-- name: GetJob :one
SELECT * FROM jobs WHERE id = @id;

-- name: ListJobs :many
SELECT *, count(*) OVER () AS rows FROM jobs
WHERE (@status::text = '' OR status = @status) AND (@kind::text = '' OR kind = @kind)
  AND (@search::text = '' OR kind ILIKE '%' || @search || '%' OR last_error ILIKE '%' || @search || '%' OR note ILIKE '%' || @search || '%')
ORDER BY CASE WHEN @sort::text = 'kind' THEN kind END,
         CASE WHEN @sort = '-kind' THEN kind END DESC NULLS LAST,
         CASE WHEN @sort = 'status' THEN status END,
         CASE WHEN @sort = '-status' THEN status END DESC NULLS LAST,
         CASE WHEN @sort = 'created' THEN created_at END,
         CASE WHEN @sort = '-created' THEN created_at END DESC NULLS LAST,
         created_at DESC, id
LIMIT @lim OFFSET @off;

-- name: DeleteOldJobs :execrows
DELETE FROM jobs WHERE status IN ('succeeded', 'failed') AND finished_at < @before;

-- name: CountDueJobs :one
-- How many could be done now, and how long the oldest has waited, for the metrics.
SELECT count(*) AS due, coalesce(extract(epoch FROM now() - min(run_after)), 0)::float8 AS oldest_seconds
FROM jobs WHERE status = 'queued' AND run_after <= now();
