-- +goose Up
-- Unix seconds; NULL for sessions without a time limit.
ALTER TABLE study_sessions ADD COLUMN deadline_at INTEGER;

-- +goose Down
ALTER TABLE study_sessions DROP COLUMN deadline_at;
