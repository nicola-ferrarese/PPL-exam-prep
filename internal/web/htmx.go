package web

import "net/http"

// HTMX is a small JavaScript library that loads parts of a page. Everything
// also works without it, with ordinary links and forms.

// isHTMX reports whether HTMX sent the request and wants only a fragment.
func isHTMX(r *http.Request) bool {
	return r.Header.Get("HX-Request") == "true"
}

// redirectWholePage makes HTMX leave the current page. After an ordinary
// redirect it would put the new page inside the old one.
func redirectWholePage(w http.ResponseWriter, target string) {
	w.Header().Set("HX-Redirect", target)
	w.WriteHeader(http.StatusNoContent)
}
