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

	"golang.org/x/crypto/bcrypt"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/store"
)

// testSystem returns a system with the given variables and input. Its output
// goes to the returned buffer.
func testSystem(env map[string]string, stdin string) (system, *bytes.Buffer) {
	var stdout bytes.Buffer
	return system{
		lookupEnv: func(key string) (string, bool) {
			v, ok := env[key]
			return v, ok
		},
		stdin:  strings.NewReader(stdin),
		stdout: &stdout,
		stderr: io.Discard,

		passwordCost: bcrypt.MinCost,
	}, &stdout
}

func TestRunRejectsBadUsage(t *testing.T) {
	for _, args := range [][]string{
		nil,
		{"fly"},
		{"serve", "extra"},
		{"import", "--unknown"},
		{"backup", "--keep", "-1"},
		{"healthcheck", "extra"},
		{"user"},
		{"user", "delete"},
		{"user", "create"},
	} {
		sys, _ := testSystem(nil, "")
		if err := run(t.Context(), args, sys); !errors.Is(err, errUsage) {
			t.Errorf("run(%q) = %v, want errUsage", args, err)
		}
	}
}

func TestImport(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	runImport := func(contentDir string, flags ...string) (string, error) {
		sys, stdout := testSystem(map[string]string{"DB_PATH": dbPath, "CONTENT_DIR": contentDir}, "")
		err := run(t.Context(), append([]string{"import"}, flags...), sys)
		return stdout.String(), err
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

func TestBackup(t *testing.T) {
	folder := t.TempDir()
	sys, stdout := testSystem(map[string]string{
		"DB_PATH": filepath.Join(folder, "test.db"), "CONTENT_DIR": "../../content",
	}, "")
	if err := run(t.Context(), []string{"backup"}, sys); err == nil {
		t.Error("backup without a database: error = nil")
	}
	for _, args := range [][]string{{"import"}, {"backup", "--keep", "1"}} {
		if err := run(t.Context(), args, sys); err != nil {
			t.Fatalf("run(%q) = %v", args, err)
		}
	}
	if out := stdout.String(); !strings.Contains(out, "Backup written to "+filepath.Join(folder, "backups")) {
		t.Errorf("output = %q", out)
	}
}

func TestUserCreate(t *testing.T) {
	const password = "correct horse"
	dbPath := filepath.Join(t.TempDir(), "test.db")
	sys, stdout := testSystem(map[string]string{"DB_PATH": dbPath}, password+"\n")

	if err := run(t.Context(), []string{"user", "create", "--username", "Nico", "--admin"}, sys); err != nil {
		t.Fatal(err)
	}
	if want := "Created admin account \"nico\"\n"; stdout.String() != want {
		t.Errorf("output = %q, want %q", stdout, want)
	}

	db, err := store.Open(t.Context(), dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	account, err := db.AccountByUsername(t.Context(), "nico")
	if err != nil {
		t.Fatal(err)
	}
	if bcrypt.CompareHashAndPassword(account.PasswordHash, []byte(password)) != nil {
		t.Error("the stored password is not the one typed")
	}
}

func TestHealthcheck(t *testing.T) {
	status := http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
	}))
	defer srv.Close()
	sys, _ := testSystem(map[string]string{"ADDR": srv.Listener.Addr().String()}, "")
	healthcheck := func() error {
		return run(t.Context(), []string{"healthcheck"}, sys)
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
