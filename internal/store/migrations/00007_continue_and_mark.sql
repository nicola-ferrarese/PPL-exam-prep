-- +goose Up
-- Practice now stays open until it is completed, finished or replaced by a new
-- one. Until now, forgotten sessions could pile up: keep only the newest.
UPDATE study_sessions
SET finished_at = coalesce(
    (SELECT max(answered_at) FROM study_items WHERE session_id = study_sessions.id),
    started_at)
WHERE finished_at IS NULL
  AND id NOT IN (
    SELECT max(id) FROM study_sessions
    WHERE finished_at IS NULL
    GROUP BY user_id, subject_id, mode);

CREATE UNIQUE INDEX one_open_study_session ON study_sessions (user_id, subject_id, mode)
WHERE finished_at IS NULL;

-- Questions the user wants to look at again.
ALTER TABLE study_items ADD COLUMN marked INTEGER NOT NULL DEFAULT 0 CHECK (marked IN (0, 1));

-- +goose Down
ALTER TABLE study_items DROP COLUMN marked;
DROP INDEX one_open_study_session;
