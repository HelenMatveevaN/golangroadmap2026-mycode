-- name: CreateUser :one
INSERT INTO users (
    email,
    name,
    age
) VALUES (
    $1,
    $2,
    $3
)
RETURNING id, email, name, age, created_at;

-- name: GetUserByID :one
SELECT id, email, name, age, created_at
FROM users
WHERE id = $1;

-- name: UpdateUser :one
UPDATE users
SET
    email = $2,
    name = $3,
    age = $4
WHERE id = $1
RETURNING id, email, name, age, created_at;

-- name: DeleteUser :execrows
DELETE FROM users
WHERE id = $1;

-- name: ListUsers :many
SELECT id, email, name, age, created_at
FROM users
ORDER BY id DESC
LIMIT $1 OFFSET $2;