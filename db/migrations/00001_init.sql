-- +goose Up
CREATE TABLE sessions (
    id text PRIMARY KEY,
    token_hash bytea NOT NULL UNIQUE,
    display_name text NOT NULL,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL
);

CREATE INDEX sessions_expires_at_idx ON sessions (expires_at);

CREATE TABLE games (
    code text PRIMARY KEY,
    host_session_id text NOT NULL,
    status text NOT NULL CHECK (status IN ('lobby', 'playing', 'finished')),
    version bigint NOT NULL,
    state jsonb NOT NULL,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL
);

CREATE INDEX games_expires_at_idx ON games (expires_at);

CREATE TABLE game_actions (
    id bigserial PRIMARY KEY,
    game_code text NOT NULL REFERENCES games (code) ON DELETE CASCADE,
    version bigint NOT NULL,
    player_id text NOT NULL,
    client_seq bigint NOT NULL,
    command jsonb NOT NULL,
    created_at timestamptz NOT NULL,
    UNIQUE (game_code, version)
);

CREATE INDEX game_actions_game_code_idx ON game_actions (game_code, version);

-- +goose Down
DROP TABLE game_actions;
DROP TABLE games;
DROP TABLE sessions;
