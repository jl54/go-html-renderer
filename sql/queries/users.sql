-- name: CreateUser :one
INSERT INTO users (id, email, firstname, lastname, password, created_at, updated_at)
    VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING (id, email, firstname, lastname, created_at, updated_at);

-- name: GetUserByEmail :one
SELECT
    *
FROM
    users
WHERE
    email = $1;
