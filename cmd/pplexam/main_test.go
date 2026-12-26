package main

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// environment returns a variable lookup backed by a map.
func environment(env map[string]string) func(string) (string, bool) {
	return func(key string) (string, bool) {
		v, ok := env[key]
		return v, ok
	}
}

func TestRunRejectsBadUsage(t *testing.T) {
	for _, args := range [][]string{
		nil,
		{"fly"},
		{"serve", "extra"},
		{"import", "--unknown"},
		{"healthcheck", "extra"},
	} {
		if err := run(t.Context(), args, environment(nil), io.Discard, io.Discard); !errors.Is(err, errUsage) {
			t.Errorf("run(%q) = %v, want errUsage", args, err)
		}
	}
}

func TestImport(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	runImport := func(contentDir string, flags ...string) (string, error) {
		var out bytes.Buffer
		env := environment(map[string]string{"DB_PATH": dbPath, "CONTENT_DIR": contentDir})
		err := run(t.Context(), append([]string{"import"}, flags...), env, &out, io.Discard)
		return out.String(), err
	}
	const contentDir = "../../content" // the real files in this repository

	out, err := runImport(contentDir, "--dry-run")
	if err != nil || !strings.Contains(out, "Content is valid") {
		t.Errorf("dry run = %q, %v", out, err)
	}
	if _, err := os.Stat(dbPath); !errors.Is(err, fs.ErrNotExist) {
		t.Error("dry run created a database")
	}

	out, err = runImport(contentDir)
	if err != nil || !strings.Contains(out, " 0 unchanged") {
		t.Errorf("first import = %q, %v", out, err)
	}
	out, err = runImport(contentDir)
	if err != nil || !strings.Contains(out, "0 added, 0 updated") {
		t.Errorf("second import = %q, %v", out, err)
	}

	if _, err = runImport(t.TempDir()); err == nil {
		t.Error("import of an empty folder: error = nil")
	}
}

func TestHealthcheck(t *testing.T) {
	status := http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
	}))
	defer srv.Close()
	env := environment(map[string]string{"ADDR": srv.Listener.Addr().String()})
	healthcheck := func() error {
		return run(t.Context(), []string{"healthcheck"}, env, io.Discard, io.Discard)
	}

	if err := healthcheck(); err != nil {
		t.Errorf("healthy server: %v", err)
	}
	status = http.StatusServiceUnavailable
	if err := healthcheck(); err == nil {
		t.Error("unhealthy server: error = nil")
	}
	srv.Close()
	if err := healthcheck(); err == nil {
		t.Error("stopped server: error = nil")
	}
}

func TestHealthURL(t *testing.T) {
	tests := map[string]string{
		":8080":          "http://localhost:8080/healthz",
		"0.0.0.0:80":     "http://localhost:80/healthz",
		"[::]:80":        "http://localhost:80/healthz",
		"127.0.0.1:9000": "http://127.0.0.1:9000/healthz",
	}
	for addr, want := range tests {
		if got, err := healthURL(addr); err != nil || got != want {
			t.Errorf("healthURL(%q) = %q, %v; want %q", addr, got, err, want)
		}
	}
}
