package web

import (
	"net/http"
	"time"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/auth"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/i18n"
)

const (
	sessionCookie  = "session"
	languageCookie = "language"

	languageCookieLifetime = 365 * 24 * time.Hour
)

func (a *app) setSessionCookie(w http.ResponseWriter, s auth.Session) {
	a.setCookie(w, sessionCookie, s.Token, time.Until(s.ExpiresAt))
}

func (a *app) clearSessionCookie(w http.ResponseWriter) {
	a.setCookie(w, sessionCookie, "", -time.Second)
}

func (a *app) setLanguageCookie(w http.ResponseWriter, language i18n.Language) {
	a.setCookie(w, languageCookie, string(language), languageCookieLifetime)
}

// setCookie sends a cookie. A negative lifetime deletes it.
func (a *app) setCookie(w http.ResponseWriter, name, value string, lifetime time.Duration) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		MaxAge:   int(lifetime.Seconds()),
		HttpOnly: true, // JavaScript cannot read it
		Secure:   a.CookieSecure,
		SameSite: http.SameSiteLaxMode, // not sent with forms on other sites
	})
}
