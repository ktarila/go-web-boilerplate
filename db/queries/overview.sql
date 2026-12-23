-- name: CountUsers :one
SELECT count(*) FILTER (WHERE active) AS active, count(*) FILTER (WHERE NOT active) AS inactive FROM users;

-- name: CountRoles :many
SELECT unnest(roles)::text AS name, count(*) AS count FROM users WHERE active GROUP BY 1 ORDER BY 2 DESC, 1;

-- name: CountJobs :many
SELECT status AS name, count(*) AS count FROM jobs GROUP BY 1 ORDER BY 1;

-- name: CountEmails :many
SELECT status AS name, count(*) AS count FROM emails GROUP BY 1 ORDER BY 1;

-- name: CountDays :many
-- How much was done on each of the last fourteen days, and how many sign-ins that includes.
SELECT to_char(d.day, 'YYYY-MM-DD')::text AS day, count(a.id) AS done, count(a.id) FILTER (WHERE a.action = 'signed in') AS sign_ins
FROM generate_series((now() AT TIME ZONE @zone::text)::date - 13, (now() AT TIME ZONE @zone::text)::date, interval '1 day') AS d (day)
LEFT JOIN audit_log a ON a.at >= now() - interval '15 days' AND (a.at AT TIME ZONE @zone::text)::date = d.day::date
GROUP BY d.day ORDER BY d.day;
