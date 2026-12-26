package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOpenAppliesConnectionOptions(t *testing.T) {
	s := openTestStore(t)
	if got := queryValue[int](t, s, `PRAGMA foreign_keys`); got != 1 {
		t.Errorf("foreign_keys = %d, want 1", got)
	}
	if got := queryValue[string](t, s, `PRAGMA journal_mode`); got != "wal" {
		t.Errorf("journal_mode = %q, want wal", got)
	}
}

func TestOpenKeepsExistingData(t *testing.T) {
	// The folder does not exist yet, and its name needs escaping in a URL.
	path := filepath.Join(t.TempDir(), "new folder?", "50%.db")

	s, err := Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	replaceBank(t, s, testBank(testQuestion("met-001", "Uno?")))
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("database is not where it should be: %v", err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Errorf("database permissions = %o, want 600", got)
	}

	s, err = Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if got := queryValue[int](t, s, `SELECT count(*) FROM questions`); got != 1 {
		t.Errorf("got %d questions after reopening, want 1", got)
	}
}
