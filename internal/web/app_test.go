package web

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"golang.org/x/crypto/bcrypt"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/auth"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/i18n"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/question"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/stats"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/store"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/study"
)

const (
	testUsername = "nico"
	testPassword = "correct horse"
)

// newTestApp returns the settings of a complete app with a real database, one
// subject and one user. Tests can change them before starting the app.
func newTestApp(t *testing.T) Options {
	t.Helper()
	db, err := store.Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	_, err = db.ReplaceBank(t.Context(), testBank())
	if err != nil {
		t.Fatal(err)
	}
	accounts, err := auth.NewService(db, bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	_, err = accounts.Register(t.Context(), auth.Registration{
		Username: testUsername, Password: testPassword, Role: auth.RoleUser, Language: i18n.Italian,
	})
	if err != nil {
		t.Fatal(err)
	}
	content := fstest.MapFS{
		"meteorologia/images/una nube.png": {Data: []byte("picture")},
		"meteorologia/nubi.md":             {Data: []byte("- [x] the answers")},
	}
	return Options{
		Logger:   slog.New(slog.DiscardHandler),
		Database: db,
		Auth:     accounts,
		Study:    study.NewService(db),
		Subjects: db,
		Stats:    stats.NewService(db),
		Importer: question.NewImporter(content, db),
		Content:  content,
	}
}

// testBank has one subject with three questions. All correct options read
// "Giusta" and all wrong ones "Errata".
func testBank() question.Bank {
	bank := question.Bank{Subjects: []question.Subject{{
		Slug: "meteorologia", NameIT: "Meteorologia", NameEN: "Meteorology",
		Exam: question.ExamRules{Questions: 16, Minutes: 20},
	}}}
	for _, id := range []string{"met-001", "met-002", "met-003"} {
		bank.Questions = append(bank.Questions, question.Question{
			ID:               id,
			SubjectSlug:      "meteorologia",
			PromptHTML:       "<p>Che <em>nube</em> è?</p>",
			Image:            &question.Image{Path: "meteorologia/images/una nube.png", Alt: "Una nube"},
			Options:          []question.Option{{HTML: "Errata"}, {HTML: "Giusta", Correct: true}},
			ExplanationHTML:  "<p>Perché sì.</p>",
			ExplanationImage: &question.Image{Path: "meteorologia/images/disegno.png", Alt: "Perché sì, in figura"},
		})
	}
	return bank
}

// browser is an HTTP client that keeps cookies but does not follow redirects,
// so that tests can check them.
type browser struct {
	t      *testing.T
	client *http.Client
	site   string
}

func openBrowser(t *testing.T, options Options) *browser {
	t.Helper()
	h, err := NewHandler(options)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return &browser{t: t, site: srv.URL, client: &http.Client{
		Jar:           jar,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

type page struct {
	status   int
	location string
	header   http.Header
	body     string
}

func (b *browser) send(req *http.Request) page {
	b.t.Helper()
	resp, err := b.client.Do(req)
	if err != nil {
		b.t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		b.t.Fatal(err)
	}
	return page{resp.StatusCode, resp.Header.Get("Location"), resp.Header, string(body)}
}

func (b *browser) request(method, path string, form url.Values) *http.Request {
	b.t.Helper()
	req, err := http.NewRequestWithContext(b.t.Context(), method, b.site+path, strings.NewReader(form.Encode()))
	if err != nil {
		b.t.Fatal(err)
	}
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	return req
}

func (b *browser) get(path string) page {
	b.t.Helper()
	return b.send(b.request(http.MethodGet, path, nil))
}

func (b *browser) post(path string, form url.Values) page {
	b.t.Helper()
	return b.send(b.request(http.MethodPost, path, form))
}

func (b *browser) login() page {
	b.t.Helper()
	return b.post("/login", credentials(testUsername, testPassword))
}

func credentials(username, password string) url.Values {
	return url.Values{"username": {username}, "password": {password}}
}

func (p page) wantRedirect(t *testing.T, location string) {
	t.Helper()
	if p.status != http.StatusSeeOther || p.location != location {
		t.Errorf("got status %d to %q, want a redirect to %q", p.status, p.location, location)
	}
}

func (p page) wantPage(t *testing.T, status int, text string) {
	t.Helper()
	if p.status != status || !strings.Contains(p.body, text) {
		t.Errorf("got status %d, want %d and a page containing %q:\n%s", p.status, status, text, p.body)
	}
}

func TestLoginAndLogout(t *testing.T) {
	b := openBrowser(t, newTestApp(t))

	b.get("/").wantRedirect(t, "/login")
	b.get("/login").wantPage(t, http.StatusOK, "<h1>Accedi</h1>")
	b.login().wantRedirect(t, "/")
	b.get("/").wantPage(t, http.StatusOK, "Ciao, nico")
	b.get("/").wantPage(t, http.StatusOK, "Meteorologia")
	b.get("/login").wantRedirect(t, "/")

	b.post("/logout", nil).wantRedirect(t, "/login")
	b.get("/").wantRedirect(t, "/login")
}

func TestLogoutEndsTheSessionOnTheServer(t *testing.T) {
	b := openBrowser(t, newTestApp(t))
	b.login()
	site, err := url.Parse(b.site)
	if err != nil {
		t.Fatal(err)
	}
	stolen := b.client.Jar.Cookies(site)
	b.post("/logout", nil)

	b.client.Jar.SetCookies(site, stolen)
	b.get("/").wantRedirect(t, "/login")
}

func TestFailedLogin(t *testing.T) {
	b := openBrowser(t, newTestApp(t))
	const typed = `<script>"wrong password"`
	p := b.post("/login", credentials(`<script>nico`, typed))
	p.wantPage(t, http.StatusUnprocessableEntity, "Nome utente o password non corretti.")
	if strings.Contains(p.body, "wrong password") {
		t.Error("the page repeats the password")
	}
	if strings.Contains(p.body, "<script>") {
		t.Error("the username is not escaped")
	}
	b.get("/").wantRedirect(t, "/login")
}

func TestLoginReturnsOnlyToThisSite(t *testing.T) {
	b := openBrowser(t, newTestApp(t))
	for next, want := range map[string]string{
		"/subjects/x?page=2":    "/subjects/x?page=2",
		"":                      "/",
		"https://evil.example":  "/",
		"//evil.example":        "/",
		`/\evil.example`:        "/",
		"/\t/evil.example":      "/",
		"javascript:alert('x')": "/",
	} {
		form := credentials(testUsername, testPassword)
		form.Set("next", next)
		b.post("/login", form).wantRedirect(t, want)
	}
}

func TestLoginIsRateLimited(t *testing.T) {
	b := openBrowser(t, newTestApp(t))
	for range credentialAttempts {
		b.post("/login", credentials(testUsername, "wrong password")).
			wantPage(t, http.StatusUnprocessableEntity, "non corretti")
	}
	// Even the right password is refused now.
	b.login().wantPage(t, http.StatusTooManyRequests, "Troppi tentativi")
}

func TestSignupIsOffByDefault(t *testing.T) {
	b := openBrowser(t, newTestApp(t))
	if got := b.get("/signup").status; got != http.StatusNotFound {
		t.Errorf("GET /signup = %d, want 404", got)
	}
	if got := b.post("/signup", credentials("anna", testPassword)).status; got != http.StatusNotFound {
		t.Errorf("POST /signup = %d, want 404", got)
	}
	if strings.Contains(b.get("/login").body, "/signup") {
		t.Error("the login page links to the sign-up page")
	}
}

func TestSignup(t *testing.T) {
	options := newTestApp(t)
	options.SignupEnabled = true
	b := openBrowser(t, options)

	b.get("/login").wantPage(t, http.StatusOK, `href="/signup"`)
	b.get("/signup").wantPage(t, http.StatusOK, "Crea un account")
	b.post("/signup", credentials("a b", testPassword)).wantPage(t, http.StatusUnprocessableEntity, "non è valido")
	b.post("/signup", credentials("anna", "short")).wantPage(t, http.StatusUnprocessableEntity, "almeno 10 caratteri")
	b.post("/signup", credentials(testUsername, testPassword)).wantPage(t, http.StatusUnprocessableEntity, "già in uso")

	form := credentials("anna", testPassword)
	form.Set("role", "admin")
	b.post("/signup", form).wantRedirect(t, "/")
	b.get("/").wantPage(t, http.StatusOK, "Ciao, anna")

	account, err := options.Auth.Login(t.Context(), "anna", testPassword)
	if err != nil {
		t.Fatal(err)
	}
	user, err := options.Auth.Authenticate(t.Context(), account.Token)
	if err != nil || user.Role != auth.RoleUser {
		t.Errorf("role = %q, %v; want %q", user.Role, err, auth.RoleUser)
	}
}

func TestLanguageSwitch(t *testing.T) {
	options := newTestApp(t)
	b := openBrowser(t, options)

	english := url.Values{"language": {"en"}, "next": {"/login"}}
	b.post("/language", english).wantRedirect(t, "/login")
	b.get("/login").wantPage(t, http.StatusOK, `<html lang="en">`)

	b.login() // the account is set to Italian
	b.get("/").wantPage(t, http.StatusOK, "Meteorologia")
	b.post("/language", english)
	b.get("/").wantPage(t, http.StatusOK, "Meteorology")

	other := openBrowser(t, options)
	other.login()
	other.get("/").wantPage(t, http.StatusOK, "Meteorology")

	if got := b.post("/language", url.Values{"language": {"fr"}}).status; got != http.StatusBadRequest {
		t.Errorf("unknown language: status = %d, want 400", got)
	}
}

func TestThemeSwitch(t *testing.T) {
	b := openBrowser(t, newTestApp(t))
	const chosen = "data-theme="
	if strings.Contains(b.get("/login").body, chosen) {
		t.Error("without a choice, the page must follow the device")
	}

	b.post("/theme", url.Values{"theme": {"dark"}, "next": {"/login"}}).wantRedirect(t, "/login")
	b.get("/login").wantPage(t, http.StatusOK, chosen+`"dark"`)
	b.login()
	b.get("/").wantPage(t, http.StatusOK, chosen+`"dark"`)
	b.post("/theme", url.Values{"theme": {"light"}}).wantRedirect(t, "/")
	b.get("/").wantPage(t, http.StatusOK, chosen+`"light"`)

	if got := b.post("/theme", url.Values{"theme": {"pink"}}).status; got != http.StatusBadRequest {
		t.Errorf("unknown theme: status = %d, want 400", got)
	}
}

func TestFormsFromOtherSitesAreRefused(t *testing.T) {
	b := openBrowser(t, newTestApp(t))
	b.login()
	req := b.request(http.MethodPost, "/logout", nil)
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	if got := b.send(req).status; got != http.StatusForbidden {
		t.Errorf("status = %d, want 403", got)
	}
	b.get("/").wantPage(t, http.StatusOK, "Ciao, nico")
}

func TestSessionCookieIsProtected(t *testing.T) {
	options := newTestApp(t)
	options.CookieSecure = true
	cookie := openBrowser(t, options).login().header.Get("Set-Cookie")
	for _, attribute := range []string{"HttpOnly", "Secure", "SameSite=Lax", "Path=/", "Max-Age="} {
		if !strings.Contains(cookie, attribute) {
			t.Errorf("cookie %q lacks %s", cookie, attribute)
		}
	}
}

func TestPagesHaveSecurityHeaders(t *testing.T) {
	header := openBrowser(t, newTestApp(t)).get("/login").header
	for name, want := range map[string]string{
		"Content-Security-Policy": "default-src 'self'",
		"X-Content-Type-Options":  "nosniff",
		"Cache-Control":           "no-store",
	} {
		if got := header.Get(name); !strings.Contains(got, want) {
			t.Errorf("%s = %q, want it to contain %q", name, got, want)
		}
	}
}

func TestStaticFiles(t *testing.T) {
	b := openBrowser(t, newTestApp(t))
	if p := b.get("/static/style.css"); p.status != http.StatusOK || !strings.HasPrefix(p.header.Get("Content-Type"), "text/css") {
		t.Errorf("style.css: status %d, type %q", p.status, p.header.Get("Content-Type"))
	}
}

// brokenDatabase fails every request.
type brokenDatabase struct{}

func (brokenDatabase) Ping(context.Context) error { return errors.New("disk on fire") }

func TestHealth(t *testing.T) {
	options := newTestApp(t)
	openBrowser(t, options).get("/healthz").wantPage(t, http.StatusOK, "ok")

	options.Database = brokenDatabase{}
	p := openBrowser(t, options).get("/healthz")
	p.wantPage(t, http.StatusServiceUnavailable, "database unavailable")
	if strings.Contains(p.body, "fire") {
		t.Error("the response leaks the internal error")
	}
}

// Every message used in a template must exist in every language.
func TestTemplatesUseKnownMessages(t *testing.T) {
	catalog, err := i18n.LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	usage := regexp.MustCompile(`\.T "([^"]+)"`)
	for _, key := range adminNotices {
		if !catalog.Has(key) {
			t.Errorf("unknown notice %q", key)
		}
	}
	for _, file := range slices.Concat(sharedFiles, pageFiles) {
		source, err := templateFiles.ReadFile("templates/" + file)
		if err != nil {
			t.Fatal(err)
		}
		for _, match := range usage.FindAllSubmatch(source, -1) {
			if key := string(match[1]); !catalog.Has(key) {
				t.Errorf("%s uses the unknown message %q", file, key)
			}
		}
	}
}

func containsAny(s string, parts ...string) bool {
	return slices.ContainsFunc(parts, func(part string) bool { return strings.Contains(s, part) })
}
