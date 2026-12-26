package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// backupName is the time.Format layout of a backup's file name. The time is in
// UTC, so sorting by name also sorts by age.
const backupName = "pplexam-20060102T150405Z.db"

// Backup writes a copy of the database file to a folder and returns its path.
// The app can keep running meanwhile. The database is not migrated, so this
// also works before an upgrade.
func Backup(ctx context.Context, dbPath, folder string, now time.Time) (string, error) {
	if _, err := os.Stat(dbPath); err != nil { // opening it would create it
		return "", fmt.Errorf("find database: %w", err)
	}
	if err := os.MkdirAll(folder, 0o750); err != nil {
		return "", fmt.Errorf("create backup folder: %w", err)
	}

	// The final name appears only once the copy is complete.
	path := filepath.Join(folder, now.UTC().Format(backupName))
	partial := path + ".partial"
	err := copyDatabase(ctx, dbPath, partial)
	if err == nil {
		err = checkDatabase(ctx, partial)
	}
	if err != nil {
		os.Remove(partial)
		return "", err
	}
	return path, os.Rename(partial, path)
}

// copyDatabase uses VACUUM INTO, which copies one consistent state. Copying the
// file itself could catch it in the middle of a change.
func copyDatabase(ctx context.Context, from, to string) error {
	if err := createPrivateFile(to); err != nil { // SQLite accepts an empty file
		return err
	}
	db, err := sql.Open("sqlite", dataSourceName(from))
	if err != nil {
		return err
	}
	defer db.Close()
	if _, err := db.ExecContext(ctx, `VACUUM INTO ?`, to); err != nil {
		return fmt.Errorf("copy database: %w", err)
	}
	return syncFile(to)
}

// syncFile makes sure that the file survives a power cut. VACUUM INTO leaves
// that to the caller.
func syncFile(path string) error {
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	return errors.Join(f.Sync(), f.Close())
}

// checkDatabase reads the whole file and looks for damage.
func checkDatabase(ctx context.Context, path string) error {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return err
	}
	defer db.Close()
	var result string
	if err := db.QueryRowContext(ctx, `PRAGMA integrity_check(1)`).Scan(&result); err != nil {
		return fmt.Errorf("check copy: %w", err)
	}
	if result != "ok" {
		return fmt.Errorf("check copy: %s", result)
	}
	return nil
}

// PruneBackups deletes all but the newest backups and returns how many it
// deleted. Files with other names are left alone.
func PruneBackups(folder string, keep int) (int, error) {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return 0, err
	}
	var names []string
	for _, entry := range entries {
		if _, err := time.Parse(backupName, entry.Name()); err == nil {
			names = append(names, entry.Name())
		}
	}
	slices.Sort(names)

	excess := names[:max(0, len(names)-keep)]
	for deleted, name := range excess {
		if err := os.Remove(filepath.Join(folder, name)); err != nil {
			return deleted, err
		}
	}
	return len(excess), nil
}
