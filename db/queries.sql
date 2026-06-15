-- name: CreateUser :one
INSERT INTO users (name, dob)
VALUES ($1, $2)
RETURNING id, name, dob;

-- name: GetUserByID :one
SELECT id, name, dob
FROM users
WHERE id = $1;

-- name: UpdateUser :one
UPDATE users
SET name = $1, dob = $2
WHERE id = $3
RETURNING id, name, dob;

-- name: DeleteUser :exec
DELETE FROM users
WHERE id = $1;

-- name: ListUsers :many
SELECT id, name, dob
FROM users
ORDER BY id ASC;

-- name: ListUsersPaginated :many
SELECT id, name, dob
FROM users
ORDER BY id ASC
LIMIT $1 OFFSET $2;
