-- name: InsertNotification :exec
INSERT INTO notifications (id, user_id, kind, title, body, link) VALUES (@id, @user_id, @kind, @title, @body, @link);

-- name: ListNotifications :many
SELECT * FROM notifications WHERE user_id = @user_id ORDER BY created_at DESC, id DESC LIMIT @lim;

-- name: CountUnreadNotifications :one
SELECT count(*) FROM notifications WHERE user_id = @user_id AND read_at IS NULL;

-- name: ReadNotification :execrows
UPDATE notifications SET read_at = now() WHERE id = @id AND user_id = @user_id AND read_at IS NULL;

-- name: ReadAllNotifications :exec
UPDATE notifications SET read_at = now() WHERE user_id = @user_id AND read_at IS NULL;

-- name: ListRecipients :many
SELECT id, name, email FROM users WHERE id = ANY (@ids::uuid[]) AND active ORDER BY name, id;

-- name: ListUserIDsWithRole :many
SELECT id FROM users WHERE active AND @role::text = ANY (roles) ORDER BY id;

-- name: DeleteReadNotificationsBefore :execrows
DELETE FROM notifications WHERE read_at IS NOT NULL AND read_at < @before;

-- name: ListNotificationsPage :many
SELECT n.*, count(*) OVER () AS total FROM notifications n
WHERE n.user_id = @user_id AND (NOT @unread::bool OR n.read_at IS NULL)
ORDER BY n.created_at DESC, n.id DESC LIMIT @lim OFFSET @off;

-- name: ReadNotificationsOfLink :execrows
-- A page opened is read: the notifications that lead to it, with or without a query after the path.
UPDATE notifications SET read_at = now()
WHERE user_id = @user_id AND read_at IS NULL AND (link = @link::text OR starts_with(link, @link::text || '?'));

-- name: DeleteNotification :execrows
DELETE FROM notifications WHERE id = @id AND user_id = @user_id;

-- name: DeleteNotificationsOf :execrows
DELETE FROM notifications WHERE user_id = @user_id AND (NOT @only_read::bool OR read_at IS NOT NULL);
