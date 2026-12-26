package web

import (
	"net/http"
	"time"
)

const (
	themeCookie         = "theme"
	themeCookieLifetime = 365 * 24 * time.Hour
)

// theme is the choice between the light and the dark colors. It belongs to the
// device and not to the account: a phone at night and a desktop may differ.
type theme string

const (
	deviceTheme theme = "" // nothing chosen: follow the device's setting
	lightTheme  theme = "light"
	darkTheme   theme = "dark"
)

func parseTheme(s string) (theme, bool) {
	switch t := theme(s); t {
	case lightTheme, darkTheme:
		return t, true
	default:
		return deviceTheme, false
	}
}

// chosenTheme returns the choice made in this browser.
func chosenTheme(r *http.Request) theme {
	cookie, err := r.Cookie(themeCookie)
	if err != nil {
		return deviceTheme
	}
	t, _ := parseTheme(cookie.Value)
	return t
}

func (a *app) setTheme(w http.ResponseWriter, r *http.Request) {
	t, ok := parseTheme(r.PostFormValue("theme"))
	if !ok {
		http.Error(w, "unknown theme", http.StatusBadRequest)
		return
	}
	a.setCookie(w, themeCookie, string(t), themeCookieLifetime)
	http.Redirect(w, r, localURL(r.PostFormValue("next")), http.StatusSeeOther)
}
