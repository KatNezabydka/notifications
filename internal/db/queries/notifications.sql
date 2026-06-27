-- name: CreateNotification :one
INSERT INTO notifications (text, status, user_id)
VALUES ($1, $2, $3)
RETURNING id, text, status, user_id, timestamp;

-- name: GetNotification :one
SELECT id, text, status, user_id, timestamp
FROM notifications
WHERE id = $1 AND user_id = $2;

-- name: ListNotifications :many
SELECT id, text, status, user_id, timestamp
FROM notifications
WHERE user_id = $1
ORDER BY id
LIMIT $2 OFFSET $3;

-- name: UpdateNotification :one
UPDATE notifications
SET text = $1, status = $2
WHERE id = $3 AND user_id = $4
RETURNING id, text, status, user_id, timestamp;

-- name: DeleteNotification :execrows
DELETE FROM notifications
WHERE id = $1 AND user_id = $2;
