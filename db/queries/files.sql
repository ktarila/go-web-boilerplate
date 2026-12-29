-- name: InsertFile :exec
INSERT INTO files (id, kind, name, content_type, size, uploaded_by)
VALUES (@id, @kind, @name, @content_type, @size, @uploaded_by);

-- name: GetFile :one
SELECT * FROM files WHERE id = @id;

-- name: AttachFile :execrows
-- Only its uploader may attach a file, once, and only to what it was uploaded for.
UPDATE files SET owner_id = @owner_id, attached_at = now()
WHERE id = @id AND kind = @kind AND owner_id IS NULL AND uploaded_by IS NOT DISTINCT FROM sqlc.narg('uploaded_by')::uuid;

-- name: DeleteFile :exec
DELETE FROM files WHERE id = @id;

-- name: DeleteAbandonedFiles :many
-- Uploads never attached to anything.
DELETE FROM files WHERE owner_id IS NULL AND created_at < @before RETURNING id;

-- name: KnownFiles :many
-- Which of these ids have a row.
SELECT id FROM files WHERE id = ANY (@ids::uuid[]);

-- name: ListFilesOf :many
-- A record's files of one kind.
SELECT * FROM files WHERE kind = @kind AND owner_id = @owner_id;

-- name: DeleteFilesOf :exec
DELETE FROM files WHERE owner_id = @owner_id;
