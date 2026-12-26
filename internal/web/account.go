package web

import (
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/auth"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/i18n"
)

// credentialsForm is the data of the login and sign-up pages. It has no
// password field, so a password can never be sent back to the browser.
type credentialsForm struct {
	Username string
	Next     string // page to open after logging in
	ErrorKey string // translation key, empty when there is no error
}

func (a *app) showLogin(w http.ResponseWriter, r *http.Request) {
	next := localURL(r.FormValue("next"))
	if visitorFrom(r).User != nil {
		http.Redirect(w, r, next, http.StatusSeeOther)
		return
	}
	a.render(w, r, http.StatusOK, loginPage, credentialsForm{Next: next})
}

func (a *app) login(w http.ResponseWriter, r *http.Request) {
	form := credentialsForm{Username: r.PostFormValue("username"), Next: localURL(r.PostFormValue("next"))}
	if !a.credentials.Allow(a.clientKey(r)) {
		form.ErrorKey = "error.rate_limited"
		a.render(w, r, http.StatusTooManyRequests, loginPage, form)
		return
	}

	session, err := a.Auth.Login(r.Context(), form.Username, r.PostFormValue("password"))
	if errors.Is(err, auth.ErrInvalidCredentials) {
		form.ErrorKey = "error.credentials"
		a.render(w, r, http.StatusUnprocessableEntity, loginPage, form)
		return
	}
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	a.setSessionCookie(w, session)
	http.Redirect(w, r, form.Next, http.StatusSeeOther)
}

func (a *app) logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookie); err == nil {
		if err := a.Auth.Logout(r.Context(), cookie.Value); err != nil {
			a.serverError(w, r, err)
			return
		}
	}
	a.clearSessionCookie(w)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (a *app) showSignup(w http.ResponseWriter, r *http.Request) {
	if visitorFrom(r).User != nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	a.render(w, r, http.StatusOK, signupPage, credentialsForm{})
}

func (a *app) signup(w http.ResponseWriter, r *http.Request) {
	form := credentialsForm{Username: r.PostFormValue("username")}
	if !a.credentials.Allow(a.clientKey(r)) {
		form.ErrorKey = "error.rate_limited"
		a.render(w, r, http.StatusTooManyRequests, signupPage, form)
		return
	}

	password := r.PostFormValue("password")
	_, err := a.Auth.Register(r.Context(), auth.Registration{
		Username: form.Username,
		Password: password,
		Role:     auth.RoleUser, // never taken from the form
		Language: visitorFrom(r).Language,
	})
	if key := registrationErrorKey(err); key != "" {
		form.ErrorKey = key
		a.render(w, r, http.StatusUnprocessableEntity, signupPage, form)
		return
	}
	if err != nil {
		a.serverError(w, r, err)
		return
	}

	session, err := a.Auth.Login(r.Context(), form.Username, password)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	a.setSessionCookie(w, session)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// registrationErrorKey returns the message for a mistake the visitor can
// correct, or "" for anything else.
func registrationErrorKey(err error) string {
	switch {
	case errors.Is(err, auth.ErrInvalidUsername):
		return "error.username_invalid"
	case errors.Is(err, auth.ErrUsernameTaken):
		return "error.username_taken"
	case errors.Is(err, auth.ErrInvalidPassword):
		return "error.password_invalid"
	default:
		return ""
	}
}

func (a *app) setLanguage(w http.ResponseWriter, r *http.Request) {
	language, ok := i18n.ParseLanguage(r.PostFormValue("language"))
	if !ok {
		http.Error(w, "unknown language", http.StatusBadRequest)
		return
	}
	if user := visitorFrom(r).User; user != nil {
		if err := a.Auth.SetLanguage(r.Context(), user.ID, language); err != nil {
			a.serverError(w, r, err)
			return
		}
	}
	a.setLanguageCookie(w, language)
	http.Redirect(w, r, localURL(r.PostFormValue("next")), http.StatusSeeOther)
}

// localURL returns target if it is a page of this site, and "/" otherwise. A
// link such as /login?next=https://evil.example must not lead users away.
func localURL(target string) string {
	const home = "/"
	// Browsers read both "//host" and "/\host" as another site.
	if !strings.HasPrefix(target, "/") || strings.HasPrefix(target, "//") || strings.Contains(target, `\`) {
		return home
	}
	if _, err := url.Parse(target); err != nil { // e.g. hidden control characters
		return home
	}
	return target
}
