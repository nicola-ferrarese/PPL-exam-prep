// Command pplexam runs the PPL exam preparation app and its maintenance tasks.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/nicola-ferrarese/ppl-exam-preparation/internal/config"
	"github.com/nicola-ferrarese/ppl-exam-preparation/internal/web"
)

const usage = `Usage: pplexam <command>

Commands:
  serve        start the web server
  healthcheck  exit with status 0 if the local server is healthy
`

var errUsage = errors.New("expected exactly one valid command")

func main() {
	// Ctrl+C sends SIGINT; "docker stop" sends SIGTERM.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, os.Args[1:], os.LookupEnv, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "pplexam:", err)
		if errors.Is(err, errUsage) {
			fmt.Fprint(os.Stderr, "\n", usage)
		}
		os.Exit(1)
	}
}

// run is main without the global state, so tests can call it directly.
func run(ctx context.Context, args []string, lookup func(string) (string, bool), logOut io.Writer) error {
	if len(args) != 1 {
		return errUsage
	}
	cfg, err := config.Load(lookup)
	if err != nil {
		return fmt.Errorf("invalid configuration:\n%w", err)
	}

	switch args[0] {
	case "serve":
		return serve(ctx, cfg, logOut)
	case "healthcheck":
		return healthcheck(ctx, cfg.Addr)
	default:
		return fmt.Errorf("unknown command %q: %w", args[0], errUsage)
	}
}

func serve(ctx context.Context, cfg config.Config, logOut io.Writer) error {
	logger := slog.New(slog.NewTextHandler(logOut, &slog.HandlerOptions{Level: cfg.LogLevel}))
	ln, err := net.Listen("tcp", cfg.Addr)
	if err != nil {
		return err
	}
	return web.Serve(ctx, ln, web.NewHandler(logger), logger, cfg.ShutdownTimeout)
}

// healthcheck lets Docker probe the server: the final image has no shell or
// curl, so the binary checks itself.
func healthcheck(ctx context.Context, addr string) error {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	if ip := net.ParseIP(host); host == "" || (ip != nil && ip.IsUnspecified()) {
		host = "localhost" // listening on every interface
	}

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+net.JoinHostPort(host, port)+"/healthz", nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unhealthy: server answered %s", resp.Status)
	}
	return nil
}
