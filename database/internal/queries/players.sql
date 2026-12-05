-- name: GetPlayerBySshKey :one
SELECT
    p.*
FROM player_keys pk
JOIN players p ON p.id = pk.player_id
WHERE pk.key = $1
    AND pk.revoked_at IS NULL;

-- name: GetPlayerByHandle :one
SELECT
    players.*
FROM players
WHERE username = $1 AND discriminator = $2;

-- name: CreatePlayer :one
INSERT INTO players (
    username,
    discriminator,
    registered_at
)
VALUES ($1, $2, $3)
RETURNING *;

-- name: TryAcquireSessionLease :one
INSERT INTO session_leases (
    player_id, auth_mode, gateway_id, state, active_game, expires_at
)
VALUES ($1, $2, $3, 'connected', NULL, statement_timestamp() + INTERVAL '30 seconds')
ON CONFLICT (player_id) DO UPDATE
SET auth_mode = EXCLUDED.auth_mode,
    gateway_id = EXCLUDED.gateway_id,
    state = 'connected',
    active_game = NULL,
    expires_at = EXCLUDED.expires_at
WHERE session_leases.expires_at <= statement_timestamp()
RETURNING session_id;

-- name: RenewSessionLease :exec
UPDATE session_leases
SET expires_at = statement_timestamp() + INTERVAL '30 seconds'
WHERE player_id = $1
    AND session_id = $2
    AND expires_at > statement_timestamp();

-- name: GetPlayerByRecoveryCode :one
SELECT p.*
FROM recovery_codes rc
JOIN players p ON p.id = rc.player_id
WHERE rc.lookup_digest = $1;

-- name: GetPlayerMatchHistory :many
SELECT
    m.*
FROM matches m
LEFT JOIN match_participants mp ON mp.match_id = m.id
WHERE mp.player_id = $1
ORDER BY m.started_at DESC;

-- name: UsernameAvailable :one
SELECT NOT EXISTS (
    SELECT 1
    FROM players
    WHERE username = $1 AND discriminator = $2
);
