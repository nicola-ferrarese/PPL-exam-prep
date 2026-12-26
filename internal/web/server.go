// Package web is the HTTP layer: routes, middleware and handlers. It contains
// no exam logic; that belongs in the domain packages.
package web

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"time"
)

// Pinger is anything whose availability can be checked, such as a database.
type Pinger interface {
	Ping(ctx context.Context) error
}

// NewHandler returns the complete application: every route plus middleware.
func NewHandler(logger *slog.Logger, database Pinger) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /healthz", handleHealth(logger, database))

	// The outermost middleware runs first, so panics are logged as 500s.
	return logRequests(logger, recoverPanics(logger, mux))
}

// handleHealth reports whether the app can do useful work, which it cannot
// without its database.
func handleHealth(logger *slog.Logger, database Pinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := database.Ping(r.Context()); err != nil {
			logger.Error("health check failed", "error", err)
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		io.WriteString(w, "ok\n")
	}
}

// Serve handles requests on ln until ctx is cancelled. It then stops accepting
// connections and gives running requests up to shutdownTimeout to finish.
func Serve(ctx context.Context, ln net.Listener, h http.Handler, logger *slog.Logger, shutdownTimeout time.Duration) error {
	srv := &http.Server{
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelWarn),
	}

	// The buffer lets the goroutine finish even if nobody reads the result.
	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve(ln) }()
	logger.Info("server started", "addr", ln.Addr().String())

	select {
	case err := <-serveErr:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}

	logger.Info("server stopping")
	// ctx is already cancelled, so the shutdown deadline needs a fresh one.
	stopCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(stopCtx); err != nil {
		return errors.Join(fmt.Errorf("shutdown: %w", err), srv.Close())
	}
	logger.Info("server stopped")
	return nil
}
