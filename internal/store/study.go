package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/question"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/study"
)

var _ study.Repository = (*Store)(nil)

// PracticeQuestions implements study.Repository.
func (s *Store) PracticeQuestions(ctx context.Context, userID int64, subjectSlug string, limit int) ([]int64, error) {
	// NULL sorts first in SQLite, so never answered questions lead.
	const query = `
		WITH answered AS (
			SELECT i.question_id, max(i.answered_at) AS last_time
			FROM study_items i
			JOIN study_sessions s ON s.id = i.session_id
			WHERE s.user_id = ? AND i.answered_at IS NOT NULL
			GROUP BY i.question_id
		)
		SELECT q.id
		FROM questions q
		JOIN subjects s ON s.id = q.subject_id
		LEFT JOIN answered a ON a.question_id = q.id
		WHERE s.slug = ? AND q.archived_at IS NULL
		ORDER BY a.last_time, random()
		LIMIT ?`
	rows, err := s.db.QueryContext(ctx, query, userID, subjectSlug, limit)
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

	const insertSession = `
		INSERT INTO study_sessions (user_id, subject_id, mode, started_at)
		SELECT ?, id, ?, ? FROM subjects WHERE slug = ?
		RETURNING id`
	var id int64
	err = tx.QueryRowContext(ctx, insertSession,
		session.UserID, session.Mode, session.StartedAt.Unix(), session.Subject.Slug).Scan(&id)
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
		SELECT ss.id, ss.user_id, ss.mode, ss.started_at, ss.finished_at,
		       s.slug, s.name_it, s.name_en, s.exam_questions, s.exam_minutes
		FROM study_sessions ss
		JOIN subjects s ON s.id = ss.subject_id
		WHERE ss.id = ? AND ss.user_id = ?`
	var session study.Session
	var startedAt int64
	var finishedAt sql.Null[int64]
	subject := &session.Subject
	err := s.db.QueryRowContext(ctx, query, sessionID, userID).Scan(
		&session.ID, &session.UserID, &session.Mode, &startedAt, &finishedAt,
		&subject.Slug, &subject.NameIT, &subject.NameEN, &subject.Exam.Questions, &subject.Exam.Minutes)
	if err != nil {
		return study.Session{}, noRowsAs(study.ErrNotFound, err)
	}
	session.StartedAt = time.Unix(startedAt, 0)
	if finishedAt.Valid {
		session.FinishedAt = time.Unix(finishedAt.V, 0)
	}

	session.Items, err = s.sessionItems(ctx, sessionID)
	if err != nil {
		return study.Session{}, fmt.Errorf("load items: %w", err)
	}
	return session, nil
}

func (s *Store) sessionItems(ctx context.Context, sessionID int64) ([]study.Item, error) {
	const query = `
		SELECT number, question_id, shuffle_seed, answered_at, is_correct, seconds_spent, chosen_option_id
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
		err := rows.Scan(&item.Number, &item.QuestionID, &item.ShuffleSeed,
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
func (s *Store) SaveAnswer(ctx context.Context, sessionID int64, number int, answer study.Answer, finished bool) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// The last condition decides who wins if two answers arrive together.
	const update = `
		UPDATE study_items
		SET answered_at = ?, is_correct = ?, seconds_spent = ?, chosen_option_id = ?
		WHERE session_id = ? AND number = ? AND answered_at IS NULL`
	result, err := tx.ExecContext(ctx, update,
		answer.At.Unix(), answer.Correct, int64(answer.Duration.Seconds()), answer.OptionID, sessionID, number)
	if err != nil {
		return err
	}
	updated, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if updated == 0 {
		return study.ErrNotCurrent
	}
	if finished {
		if err := finishSession(ctx, tx, sessionID, answer.At); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// FinishSession implements study.Repository.
func (s *Store) FinishSession(ctx context.Context, sessionID int64, at time.Time) error {
	return finishSession(ctx, s.db, sessionID, at)
}

// execer is the part that *sql.DB and *sql.Tx have in common.
type execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

func finishSession(ctx context.Context, db execer, sessionID int64, at time.Time) error {
	const update = `UPDATE study_sessions SET finished_at = ? WHERE id = ? AND finished_at IS NULL`
	_, err := db.ExecContext(ctx, update, at.Unix(), sessionID)
	return err
}

// Question implements study.Repository.
func (s *Store) Question(ctx context.Context, questionID int64) (study.Question, error) {
	const query = `SELECT prompt_html, image_path, image_alt, explanation_html FROM questions WHERE id = ?`
	var q study.Question
	var imagePath, imageAlt sql.NullString
	err := s.db.QueryRowContext(ctx, query, questionID).Scan(&q.PromptHTML, &imagePath, &imageAlt, &q.ExplanationHTML)
	if err != nil {
		return study.Question{}, noRowsAs(study.ErrNotFound, err)
	}
	if imagePath.Valid {
		q.Image = &question.Image{Path: imagePath.String, Alt: imageAlt.String}
	}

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
