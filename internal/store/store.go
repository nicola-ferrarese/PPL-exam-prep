// Package store keeps the application's data in SQLite.
package store

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"

	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite" // registers the "sqlite" driver
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// Store gives access to the database. It is safe for concurrent use.
type Store struct {
	db *sql.DB
}

// Open opens the database file, creating it if needed, and updates its schema
// to the latest version.
func Open(ctx context.Context, path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return nil, fmt.Errorf("create database folder: %w", err)
	}
	if err := createPrivateFile(path); err != nil {
		return nil, fmt.Errorf("create database file: %w", err)
	}
	db, err := sql.Open("sqlite", dataSourceName(path))
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err := migrate(ctx, db); err != nil {
		return nil, errors.Join(fmt.Errorf("migrate database %s: %w", path, err), db.Close())
	}
	return &Store{db: db}, nil
}

// createPrivateFile creates the database file, if missing, so that only its
// owner can read it. SQLite would let everyone read it.
func createPrivateFile(path string) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	return f.Close()
}

// Close releases the database.
func (s *Store) Close() error { return s.db.Close() }

// Ping reports whether the database can be reached.
func (s *Store) Ping(ctx context.Context) error { return s.db.PingContext(ctx) }

// dataSourceName sets the options that SQLite needs on every connection.
func dataSourceName(path string) string {
	options := url.Values{
		"_pragma": {
			"busy_timeout(5000)",  // wait for a lock instead of failing at once
			"journal_mode(WAL)",   // readers and a writer do not block each other
			"synchronous(NORMAL)", // recommended together with WAL
			"foreign_keys(ON)",    // SQLite does not enforce them by default
		},
		// Take the write lock at BEGIN. Otherwise a transaction that reads
		// and then writes can fail halfway.
		"_txlock": {"immediate"},
	}
	return (&url.URL{Scheme: "file", Opaque: url.PathEscape(path), RawQuery: options.Encode()}).String()
}

func migrate(ctx context.Context, db *sql.DB) error {
	files, err := fs.Sub(migrationFiles, "migrations")
	if err != nil {
		return err
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, db, files)
	if err != nil {
		return err
	}
	_, err = provider.Up(ctx)
	return err
}
