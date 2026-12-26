package web

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"strings"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/i18n"
)

//go:embed templates
var templateFiles embed.FS

// sharedFiles are available to every page.
var sharedFiles = []string{"layout.html", "partials.html"}

// Pages. Each one fills in the blocks of layout.html.
const (
	adminPage        = "admin.html"
	examPage         = "exam.html"
	examQuestionPage = "exam_question.html"
	homePage         = "home.html"
	loginPage        = "login.html"
	questionPage     = "question.html"
	signupPage       = "signup.html"
	statsPage        = "stats.html"
	subjectPage      = "subject.html"
	summaryPage      = "summary.html"
)

var pageFiles = []string{
	adminPage, examPage, examQuestionPage, homePage, loginPage,
	questionPage, signupPage, statsPage, subjectPage, summaryPage,
}

// templateSet maps a page file to its parsed template.
type templateSet map[string]*template.Template

// parseTemplates parses every page at startup, so a broken template stops the
// program at once and not when somebody opens the page.
func parseTemplates() (templateSet, error) {
	files, err := fs.Sub(templateFiles, "templates")
	if err != nil {
		return nil, err
	}
	functions := template.FuncMap{"duration": formatDuration}
	shared, err := template.New("").Funcs(functions).ParseFS(files, sharedFiles...)
	if err != nil {
		return nil, err
	}

	set := make(templateSet)
	for _, page := range pageFiles {
		// Every page needs its own copy, as they all define "content".
		t, err := shared.Clone()
		if err != nil {
			return nil, err
		}
		if set[page], err = t.ParseFS(files, page); err != nil {
			return nil, err
		}
	}
	return set, nil
}

// view is what every template receives. Data differs per page.
type view struct {
	visitor
	CurrentURL    string // where to return to after changing the language or theme
	SignupEnabled bool
	Data          any
	catalog       *i18n.Catalog
}

// T translates a message. In templates: {{.T "home.title"}}.
func (v view) T(key string, args ...any) string {
	return v.catalog.Translate(v.Language, key, args...)
}

// InSection reports whether the page is at path or below it.
func (v view) InSection(path string) bool {
	current, _, _ := strings.Cut(v.CurrentURL, "?")
	return current == path || strings.HasPrefix(current, path+"/")
}

// Languages lists the choices for the language switch.
func (v view) Languages() []i18n.Language { return i18n.Languages }

// render sends a page, or only its changing parts if HTMX asks. It is rendered
// in memory first, so that an error halfway does not leave the browser with
// half a page.
func (a *app) render(w http.ResponseWriter, r *http.Request, status int, page string, data any) {
	v := view{
		visitor:       visitorFrom(r),
		CurrentURL:    r.URL.RequestURI(),
		SignupEnabled: a.SignupEnabled,
		Data:          data,
		catalog:       a.catalog,
	}
	name := "layout.html"
	if isHTMX(r) {
		name = "fragment"
	}
	var body bytes.Buffer
	if err := a.templates[page].ExecuteTemplate(&body, name, v); err != nil {
		a.serverError(w, r, fmt.Errorf("render %s: %w", page, err))
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store") // pages are personal
	w.WriteHeader(status)
	body.WriteTo(w)
}
