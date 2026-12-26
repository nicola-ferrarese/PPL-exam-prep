package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/question"
)

// SaveImportRun implements question.Repository.
func (s *Store) SaveImportRun(ctx context.Context, run question.ImportRun) error {
	const insert = `
		INSERT INTO import_runs (ran_at, user_id, added, updated, restored, archived, unchanged, error)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`
	userID := sql.Null[int64]{V: run.UserID, Valid: run.UserID != question.CommandLine}
	c := run.Changes
	_, err := s.db.ExecContext(ctx, insert,
		run.At.Unix(), userID, c.Added, c.Updated, c.Restored, c.Archived, c.Unchanged, run.Error)
	return err
}

// ImportRuns implements question.Repository.
func (s *Store) ImportRuns(ctx context.Context, limit int) ([]question.ImportRun, error) {
	const query = `
		SELECT r.ran_at, coalesce(u.id, 0), coalesce(u.username, ''),
		       r.added, r.updated, r.restored, r.archived, r.unchanged, r.error
		FROM import_runs r
		LEFT JOIN users u ON u.id = r.user_id
		ORDER BY r.id DESC
		LIMIT ?`
	rows, err := s.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var runs []question.ImportRun
	for rows.Next() {
		var run question.ImportRun
		var ranAt int64
		c := &run.Changes
		err := rows.Scan(&ranAt, &run.UserID, &run.Username,
			&c.Added, &c.Updated, &c.Restored, &c.Archived, &c.Unchanged, &run.Error)
		if err != nil {
			return nil, err
		}
		run.At = time.Unix(ranAt, 0)
		runs = append(runs, run)
	}
	return runs, rows.Err()
}
