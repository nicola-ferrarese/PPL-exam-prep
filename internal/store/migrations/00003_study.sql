-- +goose Up
CREATE TABLE study_sessions (
    id          INTEGER PRIMARY KEY,
    user_id     INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    subject_id  INTEGER NOT NULL REFERENCES subjects (id),
    -- SQLite cannot change a CHECK later, so the next modes are already here.
    mode        TEXT    NOT NULL CHECK (mode IN ('practice', 'exam', 'mistakes')),
    started_at  INTEGER NOT NULL, -- Unix seconds, like all times here
    finished_at INTEGER -- NULL while the session is open
) STRICT;

CREATE INDEX study_sessions_by_user ON study_sessions (user_id, started_at);

CREATE TABLE study_items (
    session_id       INTEGER NOT NULL REFERENCES study_sessions (id) ON DELETE CASCADE,
    number           INTEGER NOT NULL, -- position in the session, from 1
    question_id      INTEGER NOT NULL REFERENCES questions (id),
    shuffle_seed     INTEGER NOT NULL, -- decides the order of the options
    answered_at      INTEGER, -- NULL until answered, like the next columns
    is_correct       INTEGER CHECK (is_correct IN (0, 1)),
    seconds_spent    INTEGER,
    -- Editing a question replaces its options. The result above remains.
    chosen_option_id INTEGER REFERENCES options (id) ON DELETE SET NULL,
    PRIMARY KEY (session_id, number)
) STRICT;

CREATE INDEX study_items_by_question ON study_items (question_id, answered_at);
CREATE INDEX study_items_by_option ON study_items (chosen_option_id);

-- +goose Down
DROP TABLE study_items;
DROP TABLE study_sessions;
