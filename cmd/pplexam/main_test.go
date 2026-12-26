package main

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func noEnv(string) (string, bool) { return "", false }

func TestRunRejectsBadUsage(t *testing.T) {
	for _, args := range [][]string{nil, {"fly"}, {"serve", "extra"}} {
		if err := run(t.Context(), args, noEnv, io.Discard); !errors.Is(err, errUsage) {
			t.Errorf("run(%q) = %v, want errUsage", args, err)
		}
	}
}

func TestHealthcheck(t *testing.T) {
	status := http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
	}))
	defer srv.Close()
	addr := srv.Listener.Addr().String()

	if err := healthcheck(t.Context(), addr); err != nil {
		t.Errorf("healthy server: %v", err)
	}
	status = http.StatusServiceUnavailable
	if err := healthcheck(t.Context(), addr); err == nil {
		t.Error("unhealthy server: error = nil")
	}
	srv.Close()
	if err := healthcheck(t.Context(), addr); err == nil {
		t.Error("stopped server: error = nil")
	}
}
