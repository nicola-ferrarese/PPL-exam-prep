package main

import (
	"context"
	"io"
	"log/slog"
	"net"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/config"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/store"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/web"
)

func runServe(ctx context.Context, cfg config.Config, args []string, logOut io.Writer) error {
	if err := parseFlags(newFlagSet("serve"), args); err != nil {
		return err
	}
	logger := slog.New(slog.NewTextHandler(logOut, &slog.HandlerOptions{Level: cfg.LogLevel}))

	db, err := store.Open(ctx, cfg.DBPath)
	if err != nil {
		return err
	}
	defer db.Close()

	ln, err := net.Listen("tcp", cfg.Addr)
	if err != nil {
		return err
	}
	return web.Serve(ctx, ln, web.NewHandler(logger, db), logger, cfg.ShutdownTimeout)
}
