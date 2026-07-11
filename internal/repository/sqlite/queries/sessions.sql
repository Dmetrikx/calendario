-- name: CreateSession :exec
INSERT INTO sessions (id, created_at, expires_at)
VALUES (?, ?, ?);

-- name: GetSession :one
SELECT id, created_at, expires_at
FROM sessions
WHERE id = ? AND expires_at > ?;

-- name: DeleteSession :exec
DELETE FROM sessions WHERE id = ?;

-- name: DeleteExpiredSessions :exec
DELETE FROM sessions WHERE expires_at <= ?;
