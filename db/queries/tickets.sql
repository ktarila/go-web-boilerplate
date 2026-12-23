-- name: GetTicket :one
SELECT sqlc.embed(t), a.name AS author_name, coalesce(g.name, '')::text AS assignee_name
FROM tickets t
JOIN users a ON a.id = t.author_id
LEFT JOIN users g ON g.id = t.assignee_id
WHERE t.id = @id;

-- name: LockTicket :one
-- For a change: nobody else can change the ticket until this transaction ends.
SELECT * FROM tickets WHERE id = @id FOR UPDATE;

-- name: ListTickets :many
-- An empty filter narrows nothing. author_id is how a member sees only their own.
SELECT sqlc.embed(t), a.name AS author_name, coalesce(g.name, '')::text AS assignee_name, count(*) OVER () AS total
FROM tickets t
JOIN users a ON a.id = t.author_id
LEFT JOIN users g ON g.id = t.assignee_id
WHERE (sqlc.narg('author_id')::uuid IS NULL OR t.author_id = sqlc.narg('author_id'))
  AND (sqlc.narg('assignee_id')::uuid IS NULL OR t.assignee_id = sqlc.narg('assignee_id'))
  AND (@place::text = '' OR t.place = @place)
  AND (@priority::text = '' OR t.priority = @priority)
  AND (@search::text = '' OR position(lower(@search) IN lower(t.title || ' ' || a.name || ' #' || t.number)) > 0)
ORDER BY CASE WHEN @sort::text = 'number' THEN t.number END,
         CASE WHEN @sort = '-number' THEN t.number END DESC NULLS LAST,
         CASE WHEN @sort = 'title' THEN lower(t.title) END,
         CASE WHEN @sort = '-title' THEN lower(t.title) END DESC NULLS LAST,
         CASE WHEN @sort = 'priority' THEN array_position(ARRAY['low', 'normal', 'high'], t.priority) END,
         CASE WHEN @sort = '-priority' THEN array_position(ARRAY['low', 'normal', 'high'], t.priority) END DESC NULLS LAST,
         CASE WHEN @sort = 'updated' THEN t.updated_at END,
         t.updated_at DESC, t.id
LIMIT @lim OFFSET @off;

-- name: InsertTicket :exec
INSERT INTO tickets (id, title, body, priority, place, author_id) VALUES (@id, @title, @body, @priority, @place, @author_id);

-- name: SetTicketPlace :exec
UPDATE tickets SET place = @place, updated_at = now() WHERE id = @id;

-- name: SetTicketAssignee :exec
UPDATE tickets SET assignee_id = @assignee_id, updated_at = now() WHERE id = @id;

-- name: SetTicketAnnounced :execrows
-- No row means the agents were told already, by an earlier try of the same job.
UPDATE tickets SET announced_at = now() WHERE id = @id AND announced_at IS NULL;

-- name: ListTicketReplies :many
SELECT r.id, r.body, r.created_at, r.author_id, u.name AS author_name
FROM ticket_replies r JOIN users u ON u.id = r.author_id
WHERE r.ticket_id = @ticket_id
ORDER BY r.created_at, r.id;

-- name: InsertTicketReply :exec
INSERT INTO ticket_replies (id, ticket_id, author_id, body) VALUES (@id, @ticket_id, @author_id, @body);

-- name: ListStaleTickets :many
-- Answered, and quiet since.
SELECT id FROM tickets WHERE place = 'answered' AND updated_at < @before ORDER BY updated_at LIMIT 500;

-- name: CountTicketsByPlace :many
SELECT place AS name, count(*) AS count FROM tickets
WHERE sqlc.narg('author_id')::uuid IS NULL OR author_id = sqlc.narg('author_id')
GROUP BY place;

-- name: OptionAgents :many
-- The people a ticket can be given to, for a box that searches as you type.
SELECT id::text AS value, name AS label FROM users
WHERE active AND roles && ARRAY['agent', 'admin']
  AND CASE WHEN @picked::text <> '' THEN id::text = @picked
           ELSE @search::text = '' OR position(lower(@search) IN lower(name || ' ' || email)) > 0 END
ORDER BY name, id
LIMIT @lim::int;
