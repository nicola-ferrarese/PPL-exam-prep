package store

import (
	"database/sql"
	"io/fs"
	"path/filepath"
	"testing"

	"github.com/pressly/goose/v3"
)

// Before migration 7, forgotten practice sessions could pile up.
func TestMigrationKeepsTheNewestOpenSession(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	createOldDatabase(t, path, 6, `
		INSERT INTO users (id, username, password_hash, role, language, created_at) VALUES (1, 'nico', x'00', 'user', 'it', 0);
		INSERT INTO subjects (id, slug, name_it, name_en, position, exam_questions, exam_minutes) VALUES (1, 'meteorologia', 'M', 'M', 1, 10, 10);
		INSERT INTO questions (id, external_id, subject_id, prompt_html, explanation_html, content_hash) VALUES (1, 'met-001', 1, 'Uno?', '', 'x');
		INSERT INTO study_sessions (id, user_id, subject_id, mode, started_at, finished_at) VALUES
			(1, 1, 1, 'practice', 100, 150),
			(2, 1, 1, 'practice', 200, NULL),
			(3, 1, 1, 'practice', 300, NULL),
			(4, 1, 1, 'practice', 400, NULL),
			(5, 1, 1, 'exam', 350, NULL);
		INSERT INTO study_items (session_id, number, question_id, shuffle_seed, answered_at) VALUES (2, 1, 1, 0, 210), (2, 2, 1, 0, 220);`)

	s, err := Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	// Session 2 ends with its last answer, 3 has none and ends at its start.
	const query = `SELECT group_concat(id || ':' || ifnull(finished_at, 'open'), ' ') FROM (SELECT * FROM study_sessions ORDER BY id)`
	if got, want := queryValue[string](t, s, query), "1:150 2:220 3:300 4:open 5:open"; got != want {
		t.Errorf("sessions = %q, want %q", got, want)
	}
}

// createOldDatabase creates a database with an earlier version of the schema.
func createOldDatabase(t *testing.T, path string, version int64, inserts string) {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	files, err := fs.Sub(migrationFiles, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, db, files)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.UpTo(t.Context(), version); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(t.Context(), inserts); err != nil {
		t.Fatal(err)
	}
}
