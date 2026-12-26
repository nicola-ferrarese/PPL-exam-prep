// Package config reads the application settings from environment variables.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"time"
)

// Config holds every setting the application needs. It is built once at
// startup and passed explicitly to the code that needs it.
type Config struct {
	Addr            string         // address to listen on, e.g. ":8080"
	LogLevel        slog.Level     // debug, info, warn or error
	ShutdownTimeout time.Duration  // how long to wait for running requests on exit
	DBPath          string         // SQLite file
	ContentDir      string         // folder with subjects.yaml and the questions
	CookieSecure    bool           // send cookies over HTTPS only
	SignupEnabled   bool           // let visitors create their own account
	TrustedProxies  []netip.Prefix // proxies whose X-Forwarded-For is believed
}

// Load builds a Config using lookup to read variables. Production code passes
// os.LookupEnv; tests pass a function backed by a map.
//
// All invalid settings are reported together, not just the first one.
func Load(lookup func(string) (string, bool)) (Config, error) {
	r := &reader{lookup: lookup}
	cfg := Config{
		Addr:            read(r, "ADDR", ":8080", parseAddr),
		LogLevel:        read(r, "LOG_LEVEL", slog.LevelInfo, parseLevel),
		ShutdownTimeout: read(r, "SHUTDOWN_TIMEOUT", 8*time.Second, parsePositiveDuration), // Docker kills after 10s
		DBPath:          read(r, "DB_PATH", "data/pplexam.db", parseNotEmpty),
		ContentDir:      read(r, "CONTENT_DIR", "content", parseNotEmpty),
		CookieSecure:    read(r, "COOKIE_SECURE", true, strconv.ParseBool),
		SignupEnabled:   read(r, "SIGNUP_ENABLED", false, strconv.ParseBool),
		TrustedProxies:  read(r, "TRUSTED_PROXIES", nil, parsePrefixes),
	}
	if err := errors.Join(r.errs...); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// reader collects the errors of several read calls.
type reader struct {
	lookup func(string) (string, bool)
	errs   []error
}

// read returns the parsed variable, or fallback when it is not set. It is a
// function because Go methods cannot have type parameters of their own.
func read[T any](r *reader, key string, fallback T, parse func(string) (T, error)) T {
	text, ok := r.lookup(key)
	if !ok {
		return fallback
	}
	value, err := parse(text)
	if err != nil {
		r.errs = append(r.errs, fmt.Errorf("%s: %w", key, err))
		return fallback
	}
	return value
}

func parseAddr(s string) (string, error) {
	_, _, err := net.SplitHostPort(s)
	return s, err
}

func parseLevel(s string) (slog.Level, error) {
	var level slog.Level
	err := level.UnmarshalText([]byte(s))
	return level, err
}

func parsePositiveDuration(s string) (time.Duration, error) {
	d, err := time.ParseDuration(s)
	if err == nil && d <= 0 {
		err = fmt.Errorf("must be positive, got %s", d)
	}
	return d, err
}

func parseNotEmpty(s string) (string, error) {
	if s == "" {
		return "", errors.New("must not be empty")
	}
	return s, nil
}

// parsePrefixes reads a comma-separated list such as "172.18.0.0/16,::1/128".
func parsePrefixes(s string) ([]netip.Prefix, error) {
	var prefixes []netip.Prefix
	for part := range strings.SplitSeq(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		prefix, err := netip.ParsePrefix(part)
		if err != nil {
			return nil, err
		}
		prefixes = append(prefixes, prefix)
	}
	return prefixes, nil
}
