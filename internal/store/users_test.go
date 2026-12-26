package store

import (
	"errors"
	"testing"
	"time"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/auth"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/i18n"
)

var testNow = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

func createAccount(t *testing.T, s *Store, username string) auth.Account {
	t.Helper()
	a := auth.Account{
		User:         auth.User{Username: username, Role: auth.RoleAdmin, Language: i18n.English},
		PasswordHash: []byte("hash"),
	}
	id, err := s.CreateAccount(t.Context(), a)
	if err != nil {
		t.Fatal(err)
	}
	a.ID = id
	return a
}

func createSession(t *testing.T, s *Store, tokenHash string, userID int64, expiresAt time.Time) {
	t.Helper()
	err := s.CreateLoginSession(t.Context(), auth.LoginSession{TokenHash: tokenHash, UserID: userID, ExpiresAt: expiresAt})
	if err != nil {
		t.Fatal(err)
	}
}

func disable(t *testing.T, s *Store, userID int64) {
	t.Helper()
	if _, err := s.db.ExecContext(t.Context(), `UPDATE users SET disabled_at = 1 WHERE id = ?`, userID); err != nil {
		t.Fatal(err)
	}
}

func TestAccountRoundTrip(t *testing.T) {
	s := openTestStore(t)
	want := createAccount(t, s, "nico")

	got, err := s.AccountByUsername(t.Context(), "nico")
	if err != nil {
		t.Fatal(err)
	}
	if got.User != want.User || string(got.PasswordHash) != string(want.PasswordHash) {
		t.Errorf("got %+v, want %+v", got, want)
	}

	if _, err := s.CreateAccount(t.Context(), want); !errors.Is(err, auth.ErrUsernameTaken) {
		t.Errorf("second account: error = %v, want ErrUsernameTaken", err)
	}
	if _, err := s.AccountByUsername(t.Context(), "nobody"); !errors.Is(err, auth.ErrNotFound) {
		t.Errorf("unknown user: error = %v, want ErrNotFound", err)
	}
}

func TestUserBySession(t *testing.T) {
	s := openTestStore(t)
	account := createAccount(t, s, "nico")
	createSession(t, s, "valid", account.ID, testNow.Add(time.Hour))
	createSession(t, s, "expired", account.ID, testNow)

	if got, err := s.UserBySession(t.Context(), "valid", testNow); err != nil || got != account.User {
		t.Errorf("valid session = %+v, %v; want %+v", got, err, account.User)
	}
	for _, token := range []string{"expired", "unknown"} {
		if _, err := s.UserBySession(t.Context(), token, testNow); !errors.Is(err, auth.ErrNotFound) {
			t.Errorf("%s session: error = %v, want ErrNotFound", token, err)
		}
	}
}

func TestDisabledUserIsLockedOut(t *testing.T) {
	s := openTestStore(t)
	account := createAccount(t, s, "nico")
	createSession(t, s, "token", account.ID, testNow.Add(time.Hour))
	disable(t, s, account.ID)

	if _, err := s.AccountByUsername(t.Context(), "nico"); !errors.Is(err, auth.ErrNotFound) {
		t.Errorf("account: error = %v, want ErrNotFound", err)
	}
	if _, err := s.UserBySession(t.Context(), "token", testNow); !errors.Is(err, auth.ErrNotFound) {
		t.Errorf("running session: error = %v, want ErrNotFound", err)
	}
}

func TestDeleteLoginSessions(t *testing.T) {
	s := openTestStore(t)
	id := createAccount(t, s, "nico").ID
	createSession(t, s, "expired", id, testNow)
	createSession(t, s, "logged out", id, testNow.Add(time.Hour))
	createSession(t, s, "kept", id, testNow.Add(time.Hour))

	if err := s.DeleteExpiredLoginSessions(t.Context(), testNow); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteLoginSession(t.Context(), "logged out"); err != nil {
		t.Fatal(err)
	}
	if got := queryValue[string](t, s, `SELECT group_concat(token_hash) FROM login_sessions`); got != "kept" {
		t.Errorf("remaining sessions = %q, want kept", got)
	}
}

func TestSetUserLanguage(t *testing.T) {
	s := openTestStore(t)
	account := createAccount(t, s, "nico")
	other := createAccount(t, s, "anna")
	if err := s.SetUserLanguage(t.Context(), account.ID, i18n.Italian); err != nil {
		t.Fatal(err)
	}
	for username, want := range map[string]i18n.Language{"nico": i18n.Italian, other.Username: i18n.English} {
		if got, err := s.AccountByUsername(t.Context(), username); err != nil || got.Language != want {
			t.Errorf("%s: language = %q, %v; want %q", username, got.Language, err, want)
		}
	}
}
