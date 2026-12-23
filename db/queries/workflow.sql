-- name: InsertWorkflowHistory :exec
INSERT INTO workflow_history (id, workflow, subject_id, transition, from_place, to_place, reason)
VALUES (@id, @workflow, @subject_id, @transition, @from_place, @to_place, @reason);

-- name: ListWorkflowHistory :many
SELECT h.*, coalesce(u.name, '') AS actor_name, coalesce(i.name, '') AS impersonator_name
FROM workflow_history h
LEFT JOIN users u ON u.id = h.actor_id
LEFT JOIN users i ON i.id = h.impersonator_id
WHERE h.subject_id = ANY (@subject_ids::uuid[])
ORDER BY h.at, h.id;
