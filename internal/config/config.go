// Package config reads the application settings from environment variables.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"time"
)

// Config holds every setting the application needs. It is built once at
// startup and passed explicitly to the code that needs it.
type Config struct {
	Addr            string        // address to listen on, e.g. ":8080"
	LogLevel        slog.Level    // debug, info, warn or error
	ShutdownTimeout time.Duration // how long to wait for running requests on exit
}

// Load builds a Config using lookup to read variables. Production code passes
// os.LookupEnv; tests pass a function backed by a map.
//
// All invalid settings are reported together, not just the first one.
func Load(lookup func(string) (string, bool)) (Config, error) {
	cfg := Config{
		Addr:            ":8080",
		LogLevel:        slog.LevelInfo,
		ShutdownTimeout: 8 * time.Second, // Docker kills a container after 10s
	}
	var errs []error

	if v, ok := lookup("ADDR"); ok {
		if _, _, err := net.SplitHostPort(v); err != nil {
			errs = append(errs, fmt.Errorf("ADDR: %w", err))
		}
		cfg.Addr = v
	}
	if v, ok := lookup("LOG_LEVEL"); ok {
		if err := cfg.LogLevel.UnmarshalText([]byte(v)); err != nil {
			errs = append(errs, fmt.Errorf("LOG_LEVEL: %w", err))
		}
	}
	if v, ok := lookup("SHUTDOWN_TIMEOUT"); ok {
		d, err := time.ParseDuration(v)
		switch {
		case err != nil:
			errs = append(errs, fmt.Errorf("SHUTDOWN_TIMEOUT: %w", err))
		case d <= 0:
			errs = append(errs, fmt.Errorf("SHUTDOWN_TIMEOUT: must be positive, got %s", d))
		}
		cfg.ShutdownTimeout = d
	}

	if err := errors.Join(errs...); err != nil {
		return Config{}, err
	}
	return cfg, nil
}
