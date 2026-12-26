package web

import (
	"io"
	"net/http"
)

// handleHealth reports whether the app can do useful work, which it cannot
// without its database.
func (a *app) handleHealth(w http.ResponseWriter, r *http.Request) {
	if err := a.Database.Ping(r.Context()); err != nil {
		a.Logger.Error("health check failed", "error", err)
		http.Error(w, "database unavailable", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	io.WriteString(w, "ok\n")
}
