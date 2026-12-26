package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/config"
)

const healthcheckTimeout = 3 * time.Second

// runHealthcheck lets Docker probe the server: the final image has no shell or
// curl, so the binary checks itself.
func runHealthcheck(ctx context.Context, cfg config.Config, args []string) error {
	if err := parseFlags(newFlagSet("healthcheck"), args); err != nil {
		return err
	}
	url, err := healthURL(cfg.Addr)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, healthcheckTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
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

// healthURL turns a listen address such as ":8080" into a URL to call.
func healthURL(addr string) (string, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return "", err
	}
	if ip := net.ParseIP(host); host == "" || (ip != nil && ip.IsUnspecified()) {
		host = "localhost" // the server listens on every interface
	}
	return "http://" + net.JoinHostPort(host, port) + "/healthz", nil
}
