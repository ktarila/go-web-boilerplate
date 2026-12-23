-- name: DatabaseNow :one
-- The clock every deadline is judged by.
SELECT now()::timestamptz AS now;

-- name: CurrentActor :one
SELECT coalesce(app.current_actor_id()::text, '')::text        AS actor_id,
       coalesce(app.current_impersonator_id()::text, '')::text AS impersonator_id,
       coalesce(app.current_actor_source(), '')::text AS source,
       coalesce(app.current_actor_label(), '')::text  AS label;

-- name: Announce :exec
-- A live update that no change to a table sends.
SELECT pg_notify('live', json_build_object('topic', @topic::text, 'id', @id::text)::text);
