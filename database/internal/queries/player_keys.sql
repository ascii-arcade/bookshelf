-- name: GetKey :one
SELECT *
FROM player_keys
WHERE key = $1
  AND revoked_at IS NULL;

-- name: GetKeyStatus :one
SELECT
    EXISTS (
        SELECT 1 FROM player_keys
        WHERE player_keys.key = $1 AND revoked_at IS NULL
    ) AS active,
    EXISTS (
        SELECT 1 FROM player_keys
        WHERE player_keys.key = $1 AND revoked_at IS NOT NULL
    ) AS revoked;

-- name: CreateKey :exec
INSERT INTO player_keys (key, player_id, label, created_at)
VALUES ($1, $2, $3, NOW());
