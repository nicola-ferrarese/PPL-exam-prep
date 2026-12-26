package auth

import (
	"context"
	"errors"
	"maps"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/i18n"
)

// memoryRepository is a small in-memory Repository.
type memoryRepository struct {
	accounts map[string]Account // by username
	sessions map[string]LoginSession
	disabled map[int64]bool // the last call of SetUserDisabled
}

func newMemoryRepository() *memoryRepository {
	return &memoryRepository{accounts: map[string]Account{}, sessions: map[string]LoginSession{}}
}

func (r *memoryRepository) CreateAccount(_ context.Context, a Account) (int64, error) {
	if _, taken := r.accounts[a.Username]; taken {
		return 0, ErrUsernameTaken
	}
	a.ID = int64(len(r.accounts) + 1)
	r.accounts[a.Username] = a
	return a.ID, nil
}

func (r *memoryRepository) AccountByUsername(_ context.Context, username string) (Account, error) {
	a, ok := r.accounts[username]
	if !ok {
		return Account{}, ErrNotFound
	}
	return a, nil
}

func (r *memoryRepository) SetUserLanguage(context.Context, int64, i18n.Language) error { return nil }

func (r *memoryRepository) Users(context.Context) ([]UserDetails, error) { return nil, nil }

func (r *memoryRepository) SetUserDisabled(_ context.Context, userID int64, disabled bool) error {
	r.disabled = map[int64]bool{userID: disabled}
	return nil
}

func (r *memoryRepository) SetPasswordHash(_ context.Context, userID int64, hash []byte) error {
	for username, a := range r.accounts {
		if a.ID == userID {
			a.PasswordHash = hash
			r.accounts[username] = a
			return nil
		}
	}
	return ErrNotFound
}

func (r *memoryRepository) CreateLoginSession(_ context.Context, s LoginSession) error {
	r.sessions[s.TokenHash] = s
	return nil
}

func (r *memoryRepository) UserBySession(_ context.Context, tokenHash string, now time.Time) (User, error) {
	s, ok := r.sessions[tokenHash]
	if ok && now.Before(s.ExpiresAt) {
		for _, a := range r.accounts {
			if a.ID == s.UserID {
				return a.User, nil
			}
		}
	}
	return User{}, ErrNotFound
}

func (r *memoryRepository) DeleteLoginSession(_ context.Context, tokenHash string) error {
	delete(r.sessions, tokenHash)
	return nil
}

func (r *memoryRepository) DeleteExpiredLoginSessions(_ context.Context, now time.Time) error {
	maps.DeleteFunc(r.sessions, func(_ string, s LoginSession) bool { return !now.Before(s.ExpiresAt) })
	return nil
}

const testPassword = "correct horse"

type fixture struct {
	*Service
	repo *memoryRepository
	now  time.Time
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	f := &fixture{repo: newMemoryRepository(), now: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	service, err := NewService(f.repo, bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	service.now = func() time.Time { return f.now }
	f.Service = service
	return f
}

func (f *fixture) register(t *testing.T, username string) User {
	t.Helper()
	user, err := f.Register(t.Context(), Registration{
		Username: username, Password: testPassword, Role: RoleUser, Language: i18n.Italian,
	})
	if err != nil {
		t.Fatal(err)
	}
	return user
}

func (f *fixture) login(t *testing.T, username string) Session {
	t.Helper()
	session, err := f.Login(t.Context(), username, testPassword)
	if err != nil {
		t.Fatal(err)
	}
	return session
}

func TestRegisterThenLogin(t *testing.T) {
	f := newFixture(t)
	registered := f.register(t, " Nico ")
	if registered.Username != "nico" {
		t.Errorf("username = %q, want it normalized to nico", registered.Username)
	}

	session := f.login(t, "NICO")
	user, err := f.Authenticate(t.Context(), session.Token)
	if err != nil || user != registered {
		t.Errorf("Authenticate() = %+v, %v; want %+v", user, err, registered)
	}
}

func TestRegisterRejects(t *testing.T) {
	tests := []struct {
		name, username, password string
		want                     error
	}{
		{"short username", "ab", testPassword, ErrInvalidUsername},
		{"username with space", "a b c", testPassword, ErrInvalidUsername},
		{"username with leading dot", ".nico", testPassword, ErrInvalidUsername},
		{"long username", strings.Repeat("a", 33), testPassword, ErrInvalidUsername},
		{"short password", "nico", "ninechars", ErrInvalidPassword},
		{"few characters in many bytes", "nico", "èèèèèè", ErrInvalidPassword},
		{"long password", "nico", strings.Repeat("a", 73), ErrInvalidPassword},
		{"taken username", "TAKEN", testPassword, ErrUsernameTaken},
	}
	f := newFixture(t)
	f.register(t, "taken")
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := f.Register(t.Context(), Registration{Username: tt.username, Password: tt.password})
			if !errors.Is(err, tt.want) {
				t.Errorf("Register() error = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestLoginRejectsWrongCredentials(t *testing.T) {
	f := newFixture(t)
	f.register(t, "nico")
	for _, tt := range []struct{ username, password string }{
		{"nico", "wrong password"},
		{"nico", ""},
		{"nobody", testPassword},
	} {
		if _, err := f.Login(t.Context(), tt.username, tt.password); !errors.Is(err, ErrInvalidCredentials) {
			t.Errorf("Login(%q, %q) error = %v, want ErrInvalidCredentials", tt.username, tt.password, err)
		}
	}
}

func TestSecretsAreStoredHashed(t *testing.T) {
	f := newFixture(t)
	f.register(t, "nico")
	session := f.login(t, "nico")

	if strings.Contains(string(f.repo.accounts["nico"].PasswordHash), testPassword) {
		t.Error("the password is stored as it is")
	}
	if _, found := f.repo.sessions[session.Token]; found {
		t.Error("the session token is stored as it is")
	}
}

func TestSessionEnds(t *testing.T) {
	f := newFixture(t)
	f.register(t, "nico")

	t.Run("on logout, without affecting other browsers", func(t *testing.T) {
		phone, laptop := f.login(t, "nico"), f.login(t, "nico")
		if err := f.Logout(t.Context(), phone.Token); err != nil {
			t.Fatal(err)
		}
		if _, err := f.Authenticate(t.Context(), phone.Token); !errors.Is(err, ErrNotFound) {
			t.Errorf("after logout: error = %v, want ErrNotFound", err)
		}
		if _, err := f.Authenticate(t.Context(), laptop.Token); err != nil {
			t.Errorf("the other session ended too: %v", err)
		}
	})

	t.Run("when it expires", func(t *testing.T) {
		old := f.login(t, "nico")
		f.now = old.ExpiresAt
		if _, err := f.Authenticate(t.Context(), old.Token); !errors.Is(err, ErrNotFound) {
			t.Errorf("expired session: error = %v, want ErrNotFound", err)
		}
		f.login(t, "nico")
		if len(f.repo.sessions) != 1 {
			t.Errorf("%d sessions stored, want expired ones deleted", len(f.repo.sessions))
		}
	})
}

func TestResetPassword(t *testing.T) {
	f := newFixture(t)
	user := f.register(t, "nico")
	if err := f.ResetPassword(t.Context(), user.ID, "short"); !errors.Is(err, ErrInvalidPassword) {
		t.Errorf("short password: error = %v, want ErrInvalidPassword", err)
	}
	const newPassword = "battery staple"
	if err := f.ResetPassword(t.Context(), user.ID, newPassword); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Login(t.Context(), "nico", testPassword); !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("old password: error = %v, want ErrInvalidCredentials", err)
	}
	if _, err := f.Login(t.Context(), "nico", newPassword); err != nil {
		t.Errorf("new password: %v", err)
	}
}

func TestAdminsCannotDisableThemselves(t *testing.T) {
	f := newFixture(t)
	admin, other := f.register(t, "admin"), f.register(t, "other")
	if err := f.SetDisabled(t.Context(), admin, admin.ID, true); !errors.Is(err, ErrOwnAccount) {
		t.Errorf("own account: error = %v, want ErrOwnAccount", err)
	}
	if err := f.SetDisabled(t.Context(), admin, other.ID, true); err != nil || !f.repo.disabled[other.ID] {
		t.Errorf("other account: error = %v, disabled = %v", err, f.repo.disabled)
	}
}
