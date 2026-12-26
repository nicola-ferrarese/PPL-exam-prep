package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/question"
)

// The compiler checks here that Store satisfies the interface.
var _ question.Repository = (*Store)(nil)

// ReplaceBank implements question.Repository in a single transaction.
func (s *Store) ReplaceBank(ctx context.Context, bank question.Bank) (question.Changes, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return question.Changes{}, err
	}
	defer tx.Rollback() // does nothing after a successful Commit

	subjectIDs, err := replaceSubjects(ctx, tx, bank.Subjects)
	if err != nil {
		return question.Changes{}, err
	}
	changes, err := replaceQuestions(ctx, tx, bank.Questions, subjectIDs)
	if err != nil {
		return question.Changes{}, err
	}
	if err := tx.Commit(); err != nil {
		return question.Changes{}, err
	}
	return changes, nil
}

// replaceSubjects saves the given subjects and archives all others. It returns
// the database ID of each subject by slug.
func replaceSubjects(ctx context.Context, tx *sql.Tx, subjects []question.Subject) (map[string]int64, error) {
	// Archive everything first; saving a subject brings it back.
	const archiveAll = `UPDATE subjects SET archived_at = unixepoch() WHERE archived_at IS NULL`
	if _, err := tx.ExecContext(ctx, archiveAll); err != nil {
		return nil, fmt.Errorf("archive subjects: %w", err)
	}

	const save = `
		INSERT INTO subjects (slug, position, name_it, name_en, exam_questions, exam_minutes)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT (slug) DO UPDATE SET
			position       = excluded.position,
			name_it        = excluded.name_it,
			name_en        = excluded.name_en,
			exam_questions = excluded.exam_questions,
			exam_minutes   = excluded.exam_minutes,
			archived_at    = NULL
		RETURNING id`
	ids := make(map[string]int64, len(subjects))
	for position, s := range subjects {
		var id int64
		err := tx.QueryRowContext(ctx, save,
			s.Slug, position, s.NameIT, s.NameEN, s.Exam.Questions, s.Exam.Minutes).Scan(&id)
		if err != nil {
			return nil, fmt.Errorf("save subject %s: %w", s.Slug, err)
		}
		ids[s.Slug] = id
	}
	return ids, nil
}

func replaceQuestions(ctx context.Context, tx *sql.Tx, questions []question.Question, subjectIDs map[string]int64) (question.Changes, error) {
	var changes question.Changes

	stored, err := loadStoredQuestions(ctx, tx)
	if err != nil {
		return changes, fmt.Errorf("load stored questions: %w", err)
	}

	for _, q := range questions {
		hash, err := contentHash(q)
		if err != nil {
			return changes, fmt.Errorf("hash question %s: %w", q.ID, err)
		}
		old, exists := stored[q.ID]
		delete(stored, q.ID) // whatever is left at the end was removed

		switch {
		case !exists:
			changes.Added++
		case old.archived:
			changes.Restored++
		case old.hash != hash:
			changes.Updated++
		default:
			changes.Unchanged++
			continue
		}
		if err := saveQuestion(ctx, tx, q, subjectIDs[q.SubjectSlug], hash); err != nil {
			return changes, fmt.Errorf("save question %s: %w", q.ID, err)
		}
	}

	for externalID, old := range stored {
		if old.archived {
			continue
		}
		if err := archiveQuestion(ctx, tx, old.id); err != nil {
			return changes, fmt.Errorf("archive question %s: %w", externalID, err)
		}
		changes.Archived++
	}
	return changes, nil
}

// storedQuestion is what an import must know about an existing question.
type storedQuestion struct {
	id       int64
	hash     string
	archived bool
}

// loadStoredQuestions returns all questions by external ID.
func loadStoredQuestions(ctx context.Context, tx *sql.Tx) (map[string]storedQuestion, error) {
	rows, err := tx.QueryContext(ctx, `SELECT external_id, id, content_hash, archived_at IS NOT NULL FROM questions`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	stored := make(map[string]storedQuestion)
	for rows.Next() {
		var externalID string
		var q storedQuestion
		if err := rows.Scan(&externalID, &q.id, &q.hash, &q.archived); err != nil {
			return nil, err
		}
		stored[externalID] = q
	}
	return stored, rows.Err()
}

// saveQuestion inserts or updates a question and replaces its options.
func saveQuestion(ctx context.Context, tx *sql.Tx, q question.Question, subjectID int64, hash string) error {
	var imagePath, imageAlt sql.NullString
	if q.Image != nil {
		imagePath = sql.NullString{String: q.Image.Path, Valid: true}
		imageAlt = sql.NullString{String: q.Image.Alt, Valid: true}
	}

	const save = `
		INSERT INTO questions (external_id, subject_id, prompt_html, image_path, image_alt, explanation_html, content_hash)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (external_id) DO UPDATE SET
			subject_id       = excluded.subject_id,
			prompt_html      = excluded.prompt_html,
			image_path       = excluded.image_path,
			image_alt        = excluded.image_alt,
			explanation_html = excluded.explanation_html,
			content_hash     = excluded.content_hash,
			archived_at      = NULL
		RETURNING id`
	var id int64
	err := tx.QueryRowContext(ctx, save,
		q.ID, subjectID, q.PromptHTML, imagePath, imageAlt, q.ExplanationHTML, hash).Scan(&id)
	if err != nil {
		return err
	}
	return replaceOptions(ctx, tx, id, q.Options)
}

func replaceOptions(ctx context.Context, tx *sql.Tx, questionID int64, options []question.Option) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM options WHERE question_id = ?`, questionID); err != nil {
		return fmt.Errorf("delete options: %w", err)
	}
	const insert = `INSERT INTO options (question_id, position, html, is_correct) VALUES (?, ?, ?, ?)`
	for position, o := range options {
		if _, err := tx.ExecContext(ctx, insert, questionID, position, o.HTML, o.Correct); err != nil {
			return fmt.Errorf("insert option %d: %w", position+1, err)
		}
	}
	return nil
}

func archiveQuestion(ctx context.Context, tx *sql.Tx, id int64) error {
	_, err := tx.ExecContext(ctx, `UPDATE questions SET archived_at = unixepoch() WHERE id = ?`, id)
	return err
}

// contentHash changes whenever any part of the question changes.
func contentHash(q question.Question) (string, error) {
	data, err := json.Marshal(q)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}
