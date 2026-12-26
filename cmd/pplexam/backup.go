package main

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"time"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/config"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/store"
)

// runBackup copies the database to the folder "backups" next to it.
func runBackup(ctx context.Context, cfg config.Config, args []string, stdout io.Writer) error {
	flags := newFlagSet("backup")
	keep := flags.Int("keep", 0, "how many backups to keep; 0 keeps all")
	if err := parseFlags(flags, args); err != nil {
		return err
	}
	if *keep < 0 {
		return fmt.Errorf("%w: backup: --keep must not be negative", errUsage)
	}

	folder := filepath.Join(filepath.Dir(cfg.DBPath), "backups")
	path, err := store.Backup(ctx, cfg.DBPath, folder, time.Now())
	if err != nil {
		return fmt.Errorf("backup failed: %w", err)
	}
	fmt.Fprintf(stdout, "Backup written to %s\n", path)

	if *keep == 0 {
		return nil
	}
	deleted, err := store.PruneBackups(folder, *keep)
	if err != nil {
		return fmt.Errorf("delete old backups: %w", err)
	}
	fmt.Fprintf(stdout, "Old backups deleted: %d\n", deleted)
	return nil
}
