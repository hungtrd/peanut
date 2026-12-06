-- name: InsertUser :one
INSERT INTO users (email, display_name)
VALUES ($1, $2)
RETURNING *;

-- name: GetUserByPublicID :one
SELECT *
FROM users
WHERE public_id = $1;

-- name: ListUsers :many
SELECT *
FROM users
ORDER BY id
LIMIT $1 OFFSET $2;

-- name: CountUsers :one
SELECT count(*)
FROM users;

-- name: DeleteUserByPublicID :execrows
DELETE FROM users
WHERE public_id = $1;
