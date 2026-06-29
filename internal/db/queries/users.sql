-- name: CreateUser :one
INSERT INTO users (username, password)
VALUES ($1, $2)
RETURNING id, username, password, created_at;

-- name: GetUserByUsername :one
SELECT id, username, password, created_at
FROM users
WHERE username = $1;

-- name: UserExists :one
SELECT EXISTS(SELECT 1 FROM users WHERE id = $1);

-- name: ListUserIDsAfter :many
SELECT id
FROM users
WHERE id > @after_id
ORDER BY id
LIMIT @row_limit;
