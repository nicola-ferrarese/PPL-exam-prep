-- +goose Up
CREATE TABLE subjects (
    id             INTEGER PRIMARY KEY,
    slug           TEXT    NOT NULL UNIQUE,
    position       INTEGER NOT NULL,
    name_it        TEXT    NOT NULL,
    name_en        TEXT    NOT NULL,
    exam_questions INTEGER NOT NULL CHECK (exam_questions > 0),
    exam_minutes   INTEGER NOT NULL CHECK (exam_minutes > 0),
    archived_at    INTEGER -- Unix seconds; NULL while in use
) STRICT;

CREATE TABLE questions (
    id               INTEGER PRIMARY KEY,
    external_id      TEXT    NOT NULL UNIQUE, -- the ID written in Markdown
    subject_id       INTEGER NOT NULL REFERENCES subjects (id),
    prompt_html      TEXT    NOT NULL,
    image_path       TEXT, -- NULL when there is no image
    image_alt        TEXT,
    explanation_html TEXT    NOT NULL,
    content_hash     TEXT    NOT NULL, -- tells whether an import changed it
    archived_at      INTEGER -- Unix seconds; NULL while in use
) STRICT;

CREATE INDEX questions_by_subject ON questions (subject_id) WHERE archived_at IS NULL;

CREATE TABLE options (
    id          INTEGER PRIMARY KEY,
    question_id INTEGER NOT NULL REFERENCES questions (id),
    position    INTEGER NOT NULL,
    html        TEXT    NOT NULL,
    is_correct  INTEGER NOT NULL CHECK (is_correct IN (0, 1)),
    UNIQUE (question_id, position)
) STRICT;

-- The database itself guarantees at most one correct option per question.
CREATE UNIQUE INDEX one_correct_option ON options (question_id) WHERE is_correct = 1;

-- +goose Down
DROP TABLE options;
DROP TABLE questions;
DROP TABLE subjects;
