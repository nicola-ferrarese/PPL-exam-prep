package store

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

var backupTime = time.Date(2026, 12, 26, 15, 4, 5, 0, time.FixedZone("CET", 3600))

func fileNames(t *testing.T, folder string) []string {
	t.Helper()
	entries, err := os.ReadDir(folder)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func TestBackupWhileInUse(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	s, err := Open(t.Context(), dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	createAccount(t, s, "nico")

	// Another user is in the middle of a change.
	tx, err := s.db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM users`); err != nil {
		t.Fatal(err)
	}

	folder := filepath.Join(t.TempDir(), "backups")
	path, err := Backup(t.Context(), dbPath, folder, backupTime)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"pplexam-20261226T140405Z.db"}; !slices.Equal(fileNames(t, folder), want) {
		t.Errorf("files = %q, want %q", fileNames(t, folder), want)
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("backup = %v, %v; want permissions 0600", info, err)
	}

	restored, err := Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer restored.Close()
	if _, err := restored.AccountByUsername(t.Context(), "nico"); err != nil {
		t.Errorf("account in the backup: %v", err)
	}
}

func TestBackupWithoutDatabase(t *testing.T) {
	folder := t.TempDir()
	dbPath := filepath.Join(folder, "missing.db")
	if _, err := Backup(t.Context(), dbPath, folder, backupTime); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Backup() error = %v, want ErrNotExist", err)
	}
	if names := fileNames(t, folder); len(names) != 0 {
		t.Errorf("files left behind: %q", names)
	}
}

func TestFailedBackupLeavesNoFile(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	if err := os.WriteFile(dbPath, []byte("this is not a database, but it is long enough to look at"), 0o600); err != nil {
		t.Fatal(err)
	}
	folder := t.TempDir()
	if _, err := Backup(t.Context(), dbPath, folder, backupTime); err == nil {
		t.Error("Backup() error = nil")
	}
	if names := fileNames(t, folder); len(names) != 0 {
		t.Errorf("files left behind: %q", names)
	}
}

func TestPruneBackups(t *testing.T) {
	folder := t.TempDir()
	for _, name := range []string{
		"pplexam-20260103T000000Z.db", "pplexam-20260101T000000Z.db", "pplexam-20260102T000000Z.db",
		"pplexam-before-upgrade.db", "notes.txt",
	} {
		if err := os.WriteFile(filepath.Join(folder, name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, wantDeleted := range []int{1, 0} {
		if deleted, err := PruneBackups(folder, 2); err != nil || deleted != wantDeleted {
			t.Errorf("PruneBackups() = %d, %v; want %d", deleted, err, wantDeleted)
		}
	}
	want := []string{"notes.txt", "pplexam-20260102T000000Z.db", "pplexam-20260103T000000Z.db", "pplexam-before-upgrade.db"}
	if got := fileNames(t, folder); !slices.Equal(got, want) {
		t.Errorf("files = %q, want %q", got, want)
	}
}
