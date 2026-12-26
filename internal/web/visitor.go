package web

import (
	"context"
	"errors"
	"net/http"
	"net/url"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/auth"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/i18n"
)

// visitor is whoever sent the current request.
type visitor struct {
	User     *auth.User // nil when not logged in
	Language i18n.Language
	Theme    theme
}

// visitorKey is private, so no other package can touch our context value.
type visitorKey struct{}

// identifyVisitor finds out who sent the request and makes the answer
// available through visitorFrom.
func (a *app) identifyVisitor(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, err := a.loggedInUser(r)
		if err != nil {
			a.serverError(w, r, err)
			return
		}
		v := visitor{User: user, Language: chooseLanguage(r, user), Theme: chosenTheme(r)}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), visitorKey{}, v)))
	})
}

// visitorFrom returns the visitor stored by identifyVisitor.
func visitorFrom(r *http.Request) visitor {
	v, ok := r.Context().Value(visitorKey{}).(visitor)
	if !ok {
		panic("web: route is missing identifyVisitor")
	}
	return v
}

// loggedInUser returns nil when nobody is logged in.
func (a *app) loggedInUser(r *http.Request) (*auth.User, error) {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return nil, nil // the only possible error is a missing cookie
	}
	user, err := a.Auth.Authenticate(r.Context(), cookie.Value)
	if errors.Is(err, auth.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// chooseLanguage prefers the user's setting, then the last choice made in this
// browser, then the browser's own language.
func chooseLanguage(r *http.Request, user *auth.User) i18n.Language {
	if user != nil {
		return user.Language
	}
	if cookie, err := r.Cookie(languageCookie); err == nil {
		if language, ok := i18n.ParseLanguage(cookie.Value); ok {
			return language
		}
	}
	return i18n.FromBrowser(r.Header.Get("Accept-Language"))
}

// requireLogin sends visitors who are not logged in to the login page.
func requireLogin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if visitorFrom(r).User != nil {
			next.ServeHTTP(w, r)
			return
		}
		if isHTMX(r) {
			redirectWholePage(w, loginURL(r))
			return
		}
		http.Redirect(w, r, loginURL(r), http.StatusSeeOther)
	})
}

// requireAdmin refuses everybody else. It must run after requireLogin.
func requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !visitorFrom(r).User.IsAdmin() {
			http.Error(w, "only for admins", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// loginURL returns the login page, which leads back to the requested page.
func loginURL(r *http.Request) string {
	if r.Method != http.MethodGet || r.URL.Path == "/" {
		return "/login"
	}
	return "/login?" + url.Values{"next": {r.URL.RequestURI()}}.Encode()
}
