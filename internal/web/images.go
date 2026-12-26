package web

import (
	"net/http"
	"net/url"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/question"
)

const imagePrefix = "/images/"

// showImage sends a question image from the content folder. Only images are
// served, as the Markdown files next to them contain the answers.
func (a *app) showImage(w http.ResponseWriter, r *http.Request) {
	file := r.PathValue("path")
	if !question.IsImageFile(file) {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "private, max-age=3600")
	http.ServeFileFS(w, r, a.Content, file)
}

func imageURL(file string) string {
	return (&url.URL{Path: imagePrefix + file}).EscapedPath()
}
