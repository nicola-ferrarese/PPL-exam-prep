-- +goose Up
-- The answers that count for mistakes and statistics. Those of an open exam do
-- not: they would reveal results before the end.
CREATE VIEW counted_answers AS
SELECT ss.user_id, ss.subject_id, i.session_id, i.question_id,
       i.answered_at, i.is_correct, i.seconds_spent
FROM study_items i
JOIN study_sessions ss ON ss.id = i.session_id
WHERE i.answered_at IS NOT NULL
  AND NOT (ss.mode = 'exam' AND ss.finished_at IS NULL);

-- +goose Down
DROP VIEW counted_answers;
