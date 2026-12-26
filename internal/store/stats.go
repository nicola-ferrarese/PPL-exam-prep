package store

import (
	"context"
	"time"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/stats"
)

var _ stats.Repository = (*Store)(nil)

// CloseExpiredExams implements stats.Repository and study.Repository.
func (s *Store) CloseExpiredExams(ctx context.Context, userID int64, now time.Time) error {
	const update = `
		UPDATE study_sessions
		SET finished_at = deadline_at
		WHERE user_id = ? AND mode = 'exam' AND finished_at IS NULL AND deadline_at <= ?`
	_, err := s.db.ExecContext(ctx, update, userID, now.Unix())
	return err
}

// SubjectFigures implements stats.Repository.
func (s *Store) SubjectFigures(ctx context.Context, userID int64) ([]stats.SubjectFigures, error) {
	// Answers to archived questions count, except for the share of the bank
	// that the user has seen.
	const query = `
		SELECT s.slug, s.name_it, s.name_en, s.exam_questions, s.exam_minutes,
		       (SELECT count(*) FROM questions WHERE subject_id = s.id AND archived_at IS NULL),
		       count(DISTINCT CASE WHEN q.subject_id = s.id AND q.archived_at IS NULL THEN q.id END),
		       count(a.question_id),
		       coalesce(sum(a.is_correct), 0),
		       count(DISTINCT a.session_id),
		       coalesce(sum(a.seconds_spent), 0)
		FROM subjects s
		LEFT JOIN counted_answers a ON a.subject_id = s.id AND a.user_id = ?
		LEFT JOIN questions q ON q.id = a.question_id
		WHERE s.archived_at IS NULL
		GROUP BY s.id
		ORDER BY s.position`
	rows, err := s.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subjects []stats.SubjectFigures
	for rows.Next() {
		var f stats.SubjectFigures
		var seconds int64
		err := rows.Scan(
			&f.Subject.Slug, &f.Subject.NameIT, &f.Subject.NameEN, &f.Subject.Exam.Questions, &f.Subject.Exam.Minutes,
			&f.Bank, &f.Seen, &f.Answered, &f.Correct, &f.Sessions, &seconds)
		if err != nil {
			return nil, err
		}
		f.StudyTime = time.Duration(seconds) * time.Second
		subjects = append(subjects, f)
	}
	return subjects, rows.Err()
}

// ExamScores implements stats.Repository.
func (s *Store) ExamScores(ctx context.Context, userID int64) ([]stats.ExamScore, error) {
	const query = `
		SELECT s.slug, coalesce(sum(i.is_correct), 0), count(i.answered_at), count(*)
		FROM study_sessions ss
		JOIN subjects s ON s.id = ss.subject_id
		JOIN study_items i ON i.session_id = ss.id
		WHERE ss.user_id = ? AND ss.mode = 'exam' AND ss.finished_at IS NOT NULL
		GROUP BY ss.id
		ORDER BY ss.id`
	rows, err := s.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var exams []stats.ExamScore
	for rows.Next() {
		var e stats.ExamScore
		if err := rows.Scan(&e.SubjectSlug, &e.Score.Correct, &e.Score.Answered, &e.Score.Total); err != nil {
			return nil, err
		}
		exams = append(exams, e)
	}
	return exams, rows.Err()
}

// AnswersSince implements stats.Repository.
func (s *Store) AnswersSince(ctx context.Context, userID int64, since time.Time) ([]stats.AnswerResult, error) {
	const query = `
		SELECT answered_at, is_correct
		FROM counted_answers
		WHERE user_id = ? AND answered_at >= ?
		ORDER BY answered_at`
	rows, err := s.db.QueryContext(ctx, query, userID, since.Unix())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var answers []stats.AnswerResult
	for rows.Next() {
		var a stats.AnswerResult
		var at int64
		if err := rows.Scan(&at, &a.Correct); err != nil {
			return nil, err
		}
		a.At = time.Unix(at, 0)
		answers = append(answers, a)
	}
	return answers, rows.Err()
}
