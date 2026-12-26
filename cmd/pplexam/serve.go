package main

import (
	"context"
	"log/slog"
	"net"
	"os"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/auth"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/config"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/question"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/stats"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/store"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/study"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/web"
)

func runServe(ctx context.Context, cfg config.Config, args []string, sys system) error {
	if err := parseFlags(newFlagSet("serve"), args); err != nil {
		return err
	}
	logger := slog.New(slog.NewTextHandler(sys.stderr, &slog.HandlerOptions{Level: cfg.LogLevel}))

	db, err := store.Open(ctx, cfg.DBPath)
	if err != nil {
		return err
	}
	defer db.Close()

	accounts, err := auth.NewService(db, sys.passwordCost)
	if err != nil {
		return err
	}
	content := os.DirFS(cfg.ContentDir)
	handler, err := web.NewHandler(web.Options{
		Logger:         logger,
		Database:       db,
		Auth:           accounts,
		Study:          study.NewService(db),
		Stats:          stats.NewService(db),
		Importer:       question.NewImporter(content, db),
		Subjects:       db,
		Content:        content,
		CookieSecure:   cfg.CookieSecure,
		SignupEnabled:  cfg.SignupEnabled,
		TrustedProxies: cfg.TrustedProxies,
	})
	if err != nil {
		return err
	}

	ln, err := net.Listen("tcp", cfg.Addr)
	if err != nil {
		return err
	}
	return web.Serve(ctx, ln, handler, logger, cfg.ShutdownTimeout)
}
