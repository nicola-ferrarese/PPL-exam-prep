package main

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/config"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/question"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/store"
)

func runImport(ctx context.Context, cfg config.Config, args []string, stdout io.Writer) error {
	flags := newFlagSet("import")
	dryRun := flags.Bool("dry-run", false, "check the files without storing anything")
	if err := parseFlags(flags, args); err != nil {
		return err
	}

	content := os.DirFS(cfg.ContentDir)
	if *dryRun {
		return checkContent(content, stdout)
	}
	return importContent(ctx, content, cfg.DBPath, stdout)
}

func checkContent(content fs.FS, stdout io.Writer) error {
	bank, err := question.Load(content)
	if err != nil {
		return fmt.Errorf("content is not valid:\n%w", err)
	}
	fmt.Fprintf(stdout, "Content is valid: %d subjects, %d questions\n", len(bank.Subjects), len(bank.Questions))
	return nil
}

func importContent(ctx context.Context, content fs.FS, dbPath string, stdout io.Writer) error {
	db, err := store.Open(ctx, dbPath)
	if err != nil {
		return err
	}
	defer db.Close()

	changes, err := question.NewImporter(content, db).Run(ctx, question.CommandLine)
	if err != nil {
		return fmt.Errorf("import failed, nothing was changed:\n%w", err)
	}
	fmt.Fprintf(stdout, "Import complete: %s\n", changes)
	return nil
}
