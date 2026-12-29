-- name: CreateSession :exec
INSERT INTO sessions (id, token_hash, display_name, created_at, updated_at, expires_at)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: SessionByTokenHash :one
SELECT id, token_hash, display_name, created_at, updated_at, expires_at
FROM sessions
WHERE token_hash = $1 AND expires_at > $2;

-- name: UpdateSessionName :execrows
UPDATE sessions
SET display_name = $3, updated_at = $4, expires_at = $5
WHERE id = $1 AND expires_at > $2;

-- name: DeleteExpiredSessions :exec
DELETE FROM sessions WHERE expires_at <= $1;
