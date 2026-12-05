-- name: GetGames :many
SELECT
    games.*
FROM games
WHERE enabled = true
ORDER BY name ASC;
