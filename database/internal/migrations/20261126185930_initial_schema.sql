-- +goose Up
CREATE TABLE players (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username TEXT NOT NULL,
    discriminator TEXT NOT NULL,
    registered_at TIMESTAMPTZ,
    disconnected_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE player_keys (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    player_id UUID NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    key TEXT NOT NULL,
    label TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    revoked_at TIMESTAMPTZ
);

CREATE TABLE recovery_codes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    player_id UUID NOT NULL UNIQUE REFERENCES players(id) ON DELETE CASCADE,
    lookup_digest BYTEA NOT NULL UNIQUE CHECK (octet_length(lookup_digest) = 32),
    encrypted_phrase BYTEA NOT NULL,
    nonce BYTEA NOT NULL CHECK (octet_length(nonce) = 12),
    issued_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE friends (
    player_id UUID NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    friend_id UUID NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE friend_requests (
    player_id UUID NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    friend_id UUID NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE session_leases (
    player_id UUID PRIMARY KEY REFERENCES players(id) ON DELETE CASCADE,
    session_id UUID NOT NULL DEFAULT gen_random_uuid() UNIQUE,
    auth_mode TEXT NOT NULL CHECK (auth_mode IN ('ssh_key', 'recovery', 'guest')),
    gateway_id TEXT NOT NULL,
    state TEXT NOT NULL CHECK (state IN ('connected', 'playing')),
    active_game TEXT,
    CHECK (
        (state = 'playing' AND active_game IS NOT NULL) OR
        (state = 'connected' AND active_game IS NULL)
    ),
    expires_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE games (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT NOT NULL,
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    ssh_host TEXT NOT NULL,
    ssh_port INTEGER NOT NULL CHECK (ssh_port BETWEEN 1 AND 65535),
    ssh_host_key TEXT NOT NULL
);

CREATE TABLE matches (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    game_id TEXT NOT NULL REFERENCES games(id),
    external_match_id TEXT NOT NULL,
    game_version TEXT NOT NULL,
    started_at TIMESTAMPTZ NOT NULL,
    ended_at TIMESTAMPTZ,
    status TEXT NOT NULL CHECK (status IN ('completed', 'abandoned')),
    content_digest BYTEA NOT NULL,
    
    UNIQUE (game_id, external_match_id),
    CHECK (ended_at >= started_at)
);

CREATE TABLE match_participants (
    match_id UUID NOT NULL REFERENCES matches(id) ON DELETE CASCADE,
    participant_seat INTEGER NOT NULL CHECK (participant_seat > 0),
    PRIMARY KEY (match_id, participant_seat),
    UNIQUE (match_id, player_id),
    player_id UUID REFERENCES players(id) ON DELETE SET NULL,
    name_snapshot TEXT NOT NULL,
    score INTEGER,
    winner BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE INDEX player_keys_player_idx ON player_keys (player_id);
CREATE INDEX session_leases_exiry_idx ON session_leases (expires_at);
CREATE INDEX participants_player_idx ON match_participants (player_id);
CREATE INDEX matches_game_end_idx ON matches (game_id, ended_at DESC);

CREATE INDEX friends_player_idx ON friends (player_id);
CREATE INDEX friends_friend_idx ON friends (friend_id);
CREATE INDEX requests_player_idx ON friend_requests (player_id);
CREATE INDEX requests_friend_idx ON friend_requests (friend_id);

CREATE UNIQUE INDEX player_keys_active_key_unique
ON player_keys (key)
WHERE revoked_at IS NULL;

-- +goose Down
DROP TABLE IF EXISTS match_participants;
DROP TABLE IF EXISTS matches;
DROP TABLE IF EXISTS games;
DROP TABLE IF EXISTS session_leases;
DROP TABLE IF EXISTS friend_requests;
DROP TABLE IF EXISTS friends;
DROP TABLE IF EXISTS player_keys;
DROP TABLE IF EXISTS recovery_codes;
DROP TABLE IF EXISTS players;
