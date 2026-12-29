-- name: CreateGame :exec
INSERT INTO games (code, host_session_id, status, version, state, created_at, updated_at, expires_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: GameByCode :one
SELECT code, host_session_id, status, version, state, created_at, updated_at, expires_at
FROM games
WHERE code = $1;

-- name: UpdateGame :exec
UPDATE games
SET status = $2, version = $3, state = $4, updated_at = $5, expires_at = $6
WHERE code = $1;

-- name: InsertGameAction :exec
INSERT INTO game_actions (game_code, version, player_id, client_seq, command, created_at)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: DeleteExpiredGames :exec
DELETE FROM games WHERE expires_at <= $1;
