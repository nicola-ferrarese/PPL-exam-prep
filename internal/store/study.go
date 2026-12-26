package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/study"
)

var _ study.Repository = (*Store)(nil)

// PracticeQuestions implements study.Repository.
func (s *Store) PracticeQuestions(ctx context.Context, userID int64, subjectSlug string, limit int) ([]int64, error) {
	// The inner query picks the questions; NULL sorts first in SQLite, so never
	// answered ones lead. The outer query mixes them, or a second round would
	// repeat the order of the first.
	const query = `
		WITH answered AS (
			SELECT i.question_id, max(i.answered_at) AS last_time
			FROM study_items i
			JOIN study_sessions s ON s.id = i.session_id
			WHERE s.user_id = ? AND i.answered_at IS NOT NULL
			GROUP BY i.question_id
		)
		SELECT id
		FROM (
			SELECT q.id, a.last_time
			FROM questions q
			JOIN subjects s ON s.id = q.subject_id
			LEFT JOIN answered a ON a.question_id = q.id
			WHERE s.slug = ? AND q.archived_at IS NULL
			ORDER BY a.last_time, random()
			LIMIT ?
		)
		ORDER BY last_time IS NOT NULL, random()`
	return s.queryIDs(ctx, query, userID, subjectSlug, limit)
}

// MistakeQuestions implements study.Repository.
func (s *Store) MistakeQuestions(ctx context.Context, userID int64, subjectSlug string, limit int) ([]int64, error) {
	// The window function numbers the answers to each question, newest first.
	const query = `
		WITH answers AS (
			SELECT question_id, is_correct, answered_at,
			       row_number() OVER (
			           PARTITION BY question_id
			           ORDER BY answered_at DESC, session_id DESC
			       ) AS age
			FROM counted_answers -- without open exams
			WHERE user_id = ?
		)
		SELECT q.id
		FROM questions q
		JOIN subjects s ON s.id = q.subject_id
		JOIN answers a ON a.question_id = q.id
		WHERE s.slug = ? AND q.archived_at IS NULL AND a.age = 1 AND a.is_correct = 0
		ORDER BY a.answered_at, q.id
		LIMIT ?`
	return s.queryIDs(ctx, query, userID, subjectSlug, limit)
}

// ExamQuestions implements study.Repository.
func (s *Store) ExamQuestions(ctx context.Context, subjectSlug string, limit int) ([]int64, error) {
	const query = `
		SELECT q.id
		FROM questions q
		JOIN subjects s ON s.id = q.subject_id
		WHERE s.slug = ? AND q.archived_at IS NULL
		ORDER BY random()
		LIMIT ?`
	return s.queryIDs(ctx, query, subjectSlug, limit)
}

// queryIDs runs a query that selects a single column of IDs.
func (s *Store) queryIDs(ctx context.Context, query string, args ...any) ([]int64, error) {
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// CreateSession implements study.Repository.
func (s *Store) CreateSession(ctx context.Context, session study.Session) (int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	const finishOpen = `
		UPDATE study_sessions SET finished_at = ?
		WHERE user_id = ? AND mode = ? AND finished_at IS NULL
		  AND subject_id = (SELECT id FROM subjects WHERE slug = ?)`
	_, err = tx.ExecContext(ctx, finishOpen,
		session.StartedAt.Unix(), session.UserID, session.Mode, session.Subject.Slug)
	if err != nil {
		return 0, fmt.Errorf("finish open session: %w", err)
	}

	const insertSession = `
		INSERT INTO study_sessions (user_id, subject_id, mode, started_at, deadline_at)
		SELECT ?, id, ?, ?, ? FROM subjects WHERE slug = ?
		RETURNING id`
	var id int64
	err = tx.QueryRowContext(ctx, insertSession,
		session.UserID, session.Mode, session.StartedAt.Unix(), unixOrNull(session.Deadline), session.Subject.Slug).Scan(&id)
	if err != nil {
		return 0, noRowsAs(study.ErrNotFound, err)
	}

	const insertItem = `INSERT INTO study_items (session_id, number, question_id, shuffle_seed) VALUES (?, ?, ?, ?)`
	for _, item := range session.Items {
		if _, err := tx.ExecContext(ctx, insertItem, id, item.Number, item.QuestionID, item.ShuffleSeed); err != nil {
			return 0, fmt.Errorf("insert item %d: %w", item.Number, err)
		}
	}
	return id, tx.Commit()
}

// Session implements study.Repository.
func (s *Store) Session(ctx context.Context, userID, sessionID int64) (study.Session, error) {
	const query = `
		SELECT ss.id, ss.user_id, ss.mode, ss.started_at, ss.deadline_at, ss.finished_at,
		       s.slug, s.name_it, s.name_en, s.exam_questions, s.exam_minutes
		FROM study_sessions ss
		JOIN subjects s ON s.id = ss.subject_id
		WHERE ss.id = ? AND ss.user_id = ?`
	var session study.Session
	var startedAt int64
	var deadlineAt, finishedAt sql.Null[int64]
	subject := &session.Subject
	err := s.db.QueryRowContext(ctx, query, sessionID, userID).Scan(
		&session.ID, &session.UserID, &session.Mode, &startedAt, &deadlineAt, &finishedAt,
		&subject.Slug, &subject.NameIT, &subject.NameEN, &subject.Exam.Questions, &subject.Exam.Minutes)
	if err != nil {
		return study.Session{}, noRowsAs(study.ErrNotFound, err)
	}
	session.StartedAt = time.Unix(startedAt, 0)
	session.Deadline = timeOrZero(deadlineAt)
	session.FinishedAt = timeOrZero(finishedAt)

	session.Items, err = s.sessionItems(ctx, sessionID)
	if err != nil {
		return study.Session{}, fmt.Errorf("load items: %w", err)
	}
	return session, nil
}

// unixOrNull and timeOrZero convert between a time that may be zero and a
// column that may be NULL.
func unixOrNull(t time.Time) sql.Null[int64] {
	return sql.Null[int64]{V: t.Unix(), Valid: !t.IsZero()}
}

func timeOrZero(seconds sql.Null[int64]) time.Time {
	if !seconds.Valid {
		return time.Time{}
	}
	return time.Unix(seconds.V, 0)
}

func (s *Store) sessionItems(ctx context.Context, sessionID int64) ([]study.Item, error) {
	const query = `
		SELECT number, question_id, shuffle_seed, marked, answered_at, is_correct, seconds_spent, chosen_option_id
		FROM study_items
		WHERE session_id = ?
		ORDER BY number`
	rows, err := s.db.QueryContext(ctx, query, sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []study.Item
	for rows.Next() {
		var item study.Item
		var answeredAt, secondsSpent, optionID sql.Null[int64]
		var correct sql.Null[bool]
		err := rows.Scan(&item.Number, &item.QuestionID, &item.ShuffleSeed, &item.Marked,
			&answeredAt, &correct, &secondsSpent, &optionID)
		if err != nil {
			return nil, err
		}
		if answeredAt.Valid {
			item.Answer = &study.Answer{
				OptionID: optionID.V, // 0 when NULL
				Correct:  correct.V,
				At:       time.Unix(answeredAt.V, 0),
				Duration: time.Duration(secondsSpent.V) * time.Second,
			}
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// SaveAnswer implements study.Repository.
func (s *Store) SaveAnswer(ctx context.Context, sessionID int64, number int, answer study.Answer) error {
	// The last condition decides who wins if two answers arrive together.
	const update = `
		UPDATE study_items
		SET answered_at = ?, is_correct = ?, seconds_spent = ?, chosen_option_id = ?
		WHERE session_id = ? AND number = ? AND answered_at IS NULL`
	result, err := s.db.ExecContext(ctx, update,
		answer.At.Unix(), answer.Correct, int64(answer.Duration.Seconds()), answer.OptionID, sessionID, number)
	if err != nil {
		return err
	}
	updated, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if updated == 0 {
		return study.ErrNotAnswerable
	}
	return nil
}

// ChangeAnswer implements study.Repository.
func (s *Store) ChangeAnswer(ctx context.Context, sessionID int64, number int, answer study.Answer) error {
	// The last condition refuses answers that arrive while the exam is being
	// handed in.
	const update = `
		UPDATE study_items
		SET answered_at = ?, is_correct = ?, seconds_spent = ?, chosen_option_id = ?
		WHERE session_id = ? AND number = ?
		  AND EXISTS (SELECT 1 FROM study_sessions WHERE id = session_id AND finished_at IS NULL)`
	result, err := s.db.ExecContext(ctx, update,
		answer.At.Unix(), answer.Correct, int64(answer.Duration.Seconds()), answer.OptionID, sessionID, number)
	if err != nil {
		return err
	}
	updated, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if updated == 0 {
		return study.ErrFinished
	}
	return nil
}

// MarkItem implements study.Repository.
func (s *Store) MarkItem(ctx context.Context, sessionID int64, number int, marked bool) error {
	const update = `UPDATE study_items SET marked = ? WHERE session_id = ? AND number = ?`
	_, err := s.db.ExecContext(ctx, update, marked, sessionID, number)
	return err
}

// OpenSession implements study.Repository.
func (s *Store) OpenSession(ctx context.Context, userID int64, subjectSlug string, mode study.Mode) (int64, error) {
	const query = `
		SELECT ss.id
		FROM study_sessions ss
		JOIN subjects s ON s.id = ss.subject_id
		WHERE ss.user_id = ? AND s.slug = ? AND ss.mode = ? AND ss.finished_at IS NULL`
	var id int64
	err := s.db.QueryRowContext(ctx, query, userID, subjectSlug, mode).Scan(&id)
	return id, noRowsAs(study.ErrNotFound, err)
}

// FinishSession implements study.Repository.
func (s *Store) FinishSession(ctx context.Context, sessionID int64, at time.Time) error {
	const update = `UPDATE study_sessions SET finished_at = ? WHERE id = ? AND finished_at IS NULL`
	_, err := s.db.ExecContext(ctx, update, at.Unix(), sessionID)
	return err
}

// Question implements study.Repository.
func (s *Store) Question(ctx context.Context, questionID int64) (study.Question, error) {
	const query = `
		SELECT prompt_html, image_path, image_alt,
		       explanation_html, explanation_image_path, explanation_image_alt
		FROM questions
		WHERE id = ?`
	var q study.Question
	var imagePath, imageAlt, explanationPath, explanationAlt sql.NullString
	err := s.db.QueryRowContext(ctx, query, questionID).Scan(
		&q.PromptHTML, &imagePath, &imageAlt,
		&q.ExplanationHTML, &explanationPath, &explanationAlt)
	if err != nil {
		return study.Question{}, noRowsAs(study.ErrNotFound, err)
	}
	q.Image = imageOrNil(imagePath, imageAlt)
	q.ExplanationImage = imageOrNil(explanationPath, explanationAlt)

	q.Options, err = s.questionOptions(ctx, questionID)
	if err != nil {
		return study.Question{}, fmt.Errorf("load options: %w", err)
	}
	return q, nil
}

func (s *Store) questionOptions(ctx context.Context, questionID int64) ([]study.Option, error) {
	const query = `SELECT id, html, is_correct FROM options WHERE question_id = ? ORDER BY position`
	rows, err := s.db.QueryContext(ctx, query, questionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var options []study.Option
	for rows.Next() {
		var o study.Option
		if err := rows.Scan(&o.ID, &o.HTML, &o.Correct); err != nil {
			return nil, err
		}
		options = append(options, o)
	}
	return options, rows.Err()
}
