package web

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"
	"testing/fstest"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/auth"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/i18n"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/question"
)

func register(t *testing.T, options Options, username string, role auth.Role) auth.User {
	t.Helper()
	user, err := options.Auth.Register(t.Context(), auth.Registration{
		Username: username, Password: testPassword, Role: role, Language: i18n.Italian,
	})
	if err != nil {
		t.Fatal(err)
	}
	return user
}

func registerUser(t *testing.T, options Options, username string) auth.User {
	t.Helper()
	return register(t, options, username, auth.RoleUser)
}

// openAdminBrowser returns a browser with an admin logged in.
func openAdminBrowser(t *testing.T, options Options) (*browser, auth.User) {
	t.Helper()
	admin := register(t, options, "boss", auth.RoleAdmin)
	b := openBrowser(t, options)
	b.post("/login", credentials("boss", testPassword)).wantRedirect(t, "/")
	return b, admin
}

func TestAdminPagesAreOnlyForAdmins(t *testing.T) {
	options := newTestApp(t)
	user := registerUser(t, options, "anna")
	paths := []string{"/admin/import", "/admin/users"}
	for _, action := range []string{"disable", "enable", "password"} {
		paths = append(paths, fmt.Sprintf("/admin/users/%d/%s", user.ID, action))
	}

	b := openBrowser(t, options)
	b.get("/admin").wantRedirect(t, "/login?next=%2Fadmin")
	for _, path := range paths {
		b.post(path, nil).wantRedirect(t, "/login")
	}
	b.login() // not an admin
	if got := b.get("/admin").status; got != http.StatusForbidden {
		t.Errorf("GET /admin = %d, want 403", got)
	}
	for _, path := range paths {
		if got := b.post(path, nil).status; got != http.StatusForbidden {
			t.Errorf("POST %s = %d, want 403", path, got)
		}
	}
}

func TestImportFromAdminPage(t *testing.T) {
	options := newTestApp(t)
	content := fstest.MapFS{
		"subjects.yaml": {Data: []byte("subjects: [{slug: meteorologia, name_it: Meteo, name_en: Weather, exam: {questions: 1, minutes: 1}}]")},
		"a.md":          {Data: []byte("---\nsubject: meteorologia\n---\n## met-100\n\nNuova?\n\n- [x] Sì\n- [ ] No\n")},
	}
	options.Importer = question.NewImporter(content, options.Database.(question.Repository))
	b, _ := openAdminBrowser(t, options)

	b.post("/admin/import", nil).wantRedirect(t, "/admin?notice=imported")
	p := b.get("/admin?notice=imported")
	p.wantPage(t, http.StatusOK, "Domande aggiornate.")
	p.wantPage(t, http.StatusOK, `<a href="/admin" aria-current="page">`)
	b.get("/admin").wantPage(t, http.StatusOK, "1 aggiunte, 0 modificate, 0 ripristinate, 3 archiviate, 0 invariate")
	b.get("/").wantPage(t, http.StatusOK, "Meteo")

	content["a.md"] = &fstest.MapFile{Data: []byte("---\nsubject: meteorologia\n---\n## met-100\n\n<b>Rotta\n")}
	p = b.post("/admin/import", nil)
	p.wantPage(t, http.StatusUnprocessableEntity, "Aggiornamento non riuscito")
	p.wantPage(t, http.StatusUnprocessableEntity, "a.md:4: question &#34;met-100&#34; has 0 options")

	b.get("/admin/import").wantRedirect(t, "/admin") // for example after changing the language
}

func TestAdminCreatesUsers(t *testing.T) {
	options := newTestApp(t)
	b, _ := openAdminBrowser(t, options)

	b.post("/admin/users", credentials("anna", "short")).wantPage(t, http.StatusUnprocessableEntity, "almeno 10 caratteri")
	b.post("/admin/users", credentials(testUsername, testPassword)).wantPage(t, http.StatusUnprocessableEntity, "già in uso")
	b.post("/admin/users", credentials("anna", testPassword)).wantRedirect(t, "/admin?notice=user-created")
	form := credentials("second", testPassword)
	form.Set("admin", "yes")
	b.post("/admin/users", form).wantRedirect(t, "/admin?notice=user-created")

	for username, wantStatus := range map[string]int{"anna": http.StatusForbidden, "second": http.StatusOK} {
		other := openBrowser(t, options)
		other.post("/login", credentials(username, testPassword)).wantRedirect(t, "/")
		if got := other.get("/admin").status; got != wantStatus {
			t.Errorf("%s: GET /admin = %d, want %d", username, got, wantStatus)
		}
	}
}

func TestAdminManagesUsers(t *testing.T) {
	options := newTestApp(t)
	anna := registerUser(t, options, "anna")
	b, admin := openAdminBrowser(t, options)
	annasURL := fmt.Sprintf("/admin/users/%d", anna.ID)

	other := openBrowser(t, options)
	other.post("/login", credentials("anna", testPassword)).wantRedirect(t, "/")

	b.post(annasURL+"/disable", nil).wantRedirect(t, "/admin?notice=user-changed")
	b.get("/admin").wantPage(t, http.StatusOK, "disattivato")
	other.get("/").wantRedirect(t, "/login") // at once, not only at the next login
	other.post("/login", credentials("anna", testPassword)).wantPage(t, http.StatusUnprocessableEntity, "non corretti")

	b.post(annasURL+"/enable", nil).wantRedirect(t, "/admin?notice=user-changed")
	const newPassword = "battery staple"
	b.post(annasURL+"/password", url.Values{"password": {newPassword}}).wantRedirect(t, "/admin?notice=password-reset")
	other.post("/login", credentials("anna", newPassword)).wantRedirect(t, "/")

	if got := b.post(fmt.Sprintf("/admin/users/%d/disable", admin.ID), nil).status; got != http.StatusBadRequest {
		t.Errorf("disabling yourself: status = %d, want 400", got)
	}
	if got := b.post("/admin/users/999/disable", nil).status; got != http.StatusNotFound {
		t.Errorf("unknown user: status = %d, want 404", got)
	}
}

func TestUnknownNoticeIsIgnored(t *testing.T) {
	b, _ := openAdminBrowser(t, newTestApp(t))
	p := b.get("/admin?notice=" + url.QueryEscape("<script>"))
	if p.status != http.StatusOK || containsAny(p.body, "<script>", `role="status"`) {
		t.Errorf("status %d, page shows an unknown notice:\n%s", p.status, p.body)
	}
}
