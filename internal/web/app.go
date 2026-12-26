// Package web is the HTTP layer: routes, middleware, handlers and pages. It
// contains no exam or account rules; those belong in the domain packages.
package web

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"net/netip"
	"time"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/auth"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/i18n"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/question"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/stats"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/study"
)

//go:embed static
var staticFiles embed.FS

const (
	maxBodyBytes = 64 << 10 // forms are small

	credentialAttempts = 10 // logins and sign-ups per client address...
	credentialPeriod   = 10 * time.Minute
)

// Pinger is anything whose availability can be checked, such as a database.
type Pinger interface {
	Ping(ctx context.Context) error
}

// SubjectLister provides the subjects for the home page.
type SubjectLister interface {
	SubjectSummaries(ctx context.Context) ([]question.SubjectSummary, error)
}

// Options holds what the application needs from the outside.
type Options struct {
	Logger   *slog.Logger
	Database Pinger
	Auth     *auth.Service
	Study    *study.Service
	Stats    *stats.Service
	Importer *question.Importer
	Subjects SubjectLister
	Content  fs.FS // for the images

	CookieSecure   bool
	SignupEnabled  bool
	TrustedProxies []netip.Prefix
}

// app carries the dependencies of the handlers, which are its methods.
type app struct {
	Options
	catalog     *i18n.Catalog
	templates   templateSet
	credentials *auth.RateLimiter
}

// NewHandler returns the complete application: every route plus middleware.
func NewHandler(options Options) (http.Handler, error) {
	catalog, err := i18n.LoadCatalog()
	if err != nil {
		return nil, fmt.Errorf("load translations: %w", err)
	}
	templates, err := parseTemplates()
	if err != nil {
		return nil, fmt.Errorf("parse templates: %w", err)
	}
	a := &app{
		Options:     options,
		catalog:     catalog,
		templates:   templates,
		credentials: auth.NewRateLimiter(credentialAttempts, credentialPeriod),
	}
	return a.withMiddleware(a.routes()), nil
}

func (a *app) routes() http.Handler {
	mux := http.NewServeMux()

	// Needs no visitor.
	mux.HandleFunc("GET /healthz", a.handleHealth)
	mux.Handle("GET /static/", cacheFor(5*time.Minute, http.FileServerFS(staticFiles)))

	// Open to everyone.
	public := func(pattern string, h http.HandlerFunc) {
		mux.Handle(pattern, a.identifyVisitor(h))
	}
	public("GET /login", a.showLogin)
	public("POST /login", a.login)
	public("POST /logout", a.logout)
	public("POST /language", a.setLanguage)
	public("POST /theme", a.setTheme)
	if a.SignupEnabled { // otherwise these pages do not exist
		public("GET /signup", a.showSignup)
		public("POST /signup", a.signup)
	}

	// Only for logged-in users.
	private := func(pattern string, h http.HandlerFunc) {
		mux.Handle(pattern, a.identifyVisitor(requireLogin(h)))
	}
	private("GET /{$}", a.showHome)
	private("GET "+imagePrefix+"{path...}", a.showImage)
	private("GET /subjects/{slug}", a.showSubject)
	private("POST /practice", a.startPractice)
	private("POST /mistakes", a.startMistakes)
	private("POST /exams", a.startExam)
	private("GET /sessions/{id}", a.showSession)
	private("POST /sessions/{id}/finish", a.finishSession)
	private("GET /sessions/{id}/questions/{number}", a.showQuestion)
	private("POST /sessions/{id}/questions/{number}", a.answerQuestion)
	private("POST /sessions/{id}/questions/{number}/mark", a.markQuestion)
	private("GET /stats", a.showStats)

	// Only for admins.
	admin := func(pattern string, h http.HandlerFunc) {
		mux.Handle(pattern, a.identifyVisitor(requireLogin(requireAdmin(h))))
	}
	admin("GET "+adminURL, a.showAdmin)
	// A rejected form leaves the browser at the address of the form.
	admin("GET /admin/{path...}", http.RedirectHandler(adminURL, http.StatusSeeOther).ServeHTTP)
	admin("POST /admin/import", a.runImport)
	admin("POST /admin/users", a.createUser)
	admin("POST /admin/users/{id}/disable", a.disableUser)
	admin("POST /admin/users/{id}/enable", a.enableUser)
	admin("POST /admin/users/{id}/password", a.resetPassword)

	return mux
}

// withMiddleware wraps h. The first wrapper listed here is the innermost, so
// requests pass through them from bottom to top.
func (a *app) withMiddleware(h http.Handler) http.Handler {
	h = http.MaxBytesHandler(h, maxBodyBytes)
	h = http.NewCrossOriginProtection().Handler(h) // stops CSRF
	h = secureHeaders(h)
	h = recoverPanics(a.Logger, h)
	return logRequests(a.Logger, h)
}

// serverError logs err and shows a generic message, without the details.
func (a *app) serverError(w http.ResponseWriter, r *http.Request, err error) {
	a.Logger.Error("request failed", "method", r.Method, "path", r.URL.Path, "error", err)
	http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
}
