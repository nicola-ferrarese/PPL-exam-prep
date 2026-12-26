-- +goose Up
CREATE TABLE import_runs (
    id        INTEGER PRIMARY KEY,
    ran_at    INTEGER NOT NULL, -- Unix seconds
    user_id   INTEGER REFERENCES users (id) ON DELETE SET NULL, -- NULL for the command line
    added     INTEGER NOT NULL,
    updated   INTEGER NOT NULL,
    restored  INTEGER NOT NULL,
    archived  INTEGER NOT NULL,
    unchanged INTEGER NOT NULL,
    error     TEXT    NOT NULL -- empty when it worked
) STRICT;

-- +goose Down
DROP TABLE import_runs;
