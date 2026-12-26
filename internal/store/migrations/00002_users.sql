-- +goose Up
CREATE TABLE users (
    id            INTEGER PRIMARY KEY,
    username      TEXT    NOT NULL UNIQUE, -- always lowercase
    password_hash BLOB    NOT NULL,
    role          TEXT    NOT NULL CHECK (role IN ('user', 'admin')),
    language      TEXT    NOT NULL CHECK (language IN ('it', 'en')),
    created_at    INTEGER NOT NULL DEFAULT (unixepoch()),
    disabled_at   INTEGER -- Unix seconds; NULL while active
) STRICT;

CREATE TABLE login_sessions (
    token_hash TEXT    PRIMARY KEY,
    user_id    INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    expires_at INTEGER NOT NULL -- Unix seconds
) STRICT;

CREATE INDEX login_sessions_by_user ON login_sessions (user_id);
CREATE INDEX login_sessions_by_expiry ON login_sessions (expires_at);

-- +goose Down
DROP TABLE login_sessions;
DROP TABLE users;
