-- name: CreateUser :exec
INSERT INTO users(id, created_at, updated_at, name,api_key)
VALUES (?, ?, ?, ?,
  SHA2(RANDOM_BYTES(32), 256)
  );

-- name: GetUser :one
SELECT * FROM users
WHERE id = ?;


-- name: GetUserByAPIKey :one
SELECT * FROM users
WHERE api_key = ?;