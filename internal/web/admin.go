package web

import (
	"errors"
	"net/http"
	"net/url"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/auth"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/i18n"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/question"
)

const adminURL = "/admin"

// Messages shown after an action. The redirect carries the name in the URL.
var adminNotices = map[string]string{
	"imported":       "admin.notice_imported",
	"user-created":   "admin.notice_user_created",
	"user-changed":   "admin.notice_user_changed",
	"password-reset": "admin.notice_password_reset",
}

// adminView is the data of the admin page.
type adminView struct {
	NoticeKey string // translation key, empty when there is no notice
	ErrorKey  string // translation key, empty when there is no error
	Username  string // typed into the form for a new user
	Imports   []question.ImportRun
	Users     []adminUser
}

type adminUser struct {
	auth.UserDetails
	IsSelf bool
}

func (a *app) showAdmin(w http.ResponseWriter, r *http.Request) {
	a.renderAdmin(w, r, http.StatusOK, adminView{NoticeKey: adminNotices[r.FormValue("notice")]})
}

// renderAdmin completes the view with the current imports and users.
func (a *app) renderAdmin(w http.ResponseWriter, r *http.Request, status int, view adminView) {
	var err error
	if view.Imports, err = a.Importer.History(r.Context()); err != nil {
		a.serverError(w, r, err)
		return
	}
	users, err := a.Auth.Users(r.Context())
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	for _, user := range users {
		view.Users = append(view.Users, adminUser{UserDetails: user, IsSelf: user.ID == visitorFrom(r).User.ID})
	}
	a.render(w, r, status, adminPage, view)
}

func (a *app) runImport(w http.ResponseWriter, r *http.Request) {
	user := visitorFrom(r).User
	changes, err := a.Importer.Run(r.Context(), user.ID)
	switch {
	case errors.Is(err, question.ErrImportRunning):
		a.renderAdmin(w, r, http.StatusConflict, adminView{ErrorKey: "admin.error_import_running"})
	case err != nil:
		// The history on the page shows the details.
		a.Logger.Warn("import failed", "user", user.Username, "error", err)
		a.renderAdmin(w, r, http.StatusUnprocessableEntity, adminView{ErrorKey: "admin.error_import"})
	default:
		a.Logger.Info("questions imported", "user", user.Username, "changes", changes.String())
		redirectToAdmin(w, r, "imported")
	}
}

func (a *app) createUser(w http.ResponseWriter, r *http.Request) {
	role := auth.RoleUser
	if r.PostFormValue("admin") != "" {
		role = auth.RoleAdmin
	}
	username := r.PostFormValue("username")
	_, err := a.Auth.Register(r.Context(), auth.Registration{
		Username: username,
		Password: r.PostFormValue("password"),
		Role:     role,
		Language: i18n.Languages[0],
	})
	a.finishUserAction(w, r, err, "user-created", adminView{Username: username})
}

func (a *app) disableUser(w http.ResponseWriter, r *http.Request) {
	a.setUserDisabled(w, r, true)
}

func (a *app) enableUser(w http.ResponseWriter, r *http.Request) {
	a.setUserDisabled(w, r, false)
}

func (a *app) setUserDisabled(w http.ResponseWriter, r *http.Request, disabled bool) {
	err := a.Auth.SetDisabled(r.Context(), *visitorFrom(r).User, int64(pathNumber(r, "id")), disabled)
	a.finishUserAction(w, r, err, "user-changed", adminView{})
}

func (a *app) resetPassword(w http.ResponseWriter, r *http.Request) {
	err := a.Auth.ResetPassword(r.Context(), int64(pathNumber(r, "id")), r.PostFormValue("password"))
	a.finishUserAction(w, r, err, "password-reset", adminView{})
}

// finishUserAction reports the outcome of an action on an account. The view
// is shown again if the admin can correct the mistake.
func (a *app) finishUserAction(w http.ResponseWriter, r *http.Request, err error, notice string, view adminView) {
	view.ErrorKey = registrationErrorKey(err)
	switch {
	case err == nil:
		redirectToAdmin(w, r, notice)
	case view.ErrorKey != "":
		a.renderAdmin(w, r, http.StatusUnprocessableEntity, view)
	case errors.Is(err, auth.ErrNotFound):
		http.NotFound(w, r)
	case errors.Is(err, auth.ErrOwnAccount):
		http.Error(w, err.Error(), http.StatusBadRequest) // the page has no such button
	default:
		a.serverError(w, r, err)
	}
}

func redirectToAdmin(w http.ResponseWriter, r *http.Request, notice string) {
	http.Redirect(w, r, adminURL+"?"+url.Values{"notice": {notice}}.Encode(), http.StatusSeeOther)
}
