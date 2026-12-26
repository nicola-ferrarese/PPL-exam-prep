// Package auth manages accounts, passwords and login sessions. Like the
// question package, it knows nothing about SQL or HTTP.
package auth

import (
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/i18n"
)

// Role decides what a user may do.
type Role string

const (
	RoleUser  Role = "user"
	RoleAdmin Role = "admin"
)

// User is an account, without its password hash. The hash stays inside this
// package and the store, so it cannot end up on a page by accident.
type User struct {
	ID       int64
	Username string
	Role     Role
	Language i18n.Language
}

// IsAdmin reports whether the user may open the admin pages.
func (u User) IsAdmin() bool { return u.Role == RoleAdmin }

// UserDetails is what an admin sees about an account.
type UserDetails struct {
	User
	CreatedAt time.Time
	Disabled  bool
}

// Registration is what somebody chooses when an account is created.
type Registration struct {
	Username string
	Password string
	Role     Role
	Language i18n.Language
}

const (
	minPasswordCharacters = 10
	maxPasswordBytes      = 72 // bcrypt cannot use more
)

// Errors that callers are expected to handle.
var (
	ErrInvalidCredentials = errors.New("wrong username or password")
	ErrInvalidUsername    = errors.New("username must have 3 to 32 letters, digits, dots, hyphens or underscores, and start with a letter or digit")
	ErrInvalidPassword    = errors.New("password must have at least 10 characters and at most 72 bytes")
	ErrUsernameTaken      = errors.New("username is already taken")
	ErrOwnAccount         = errors.New("you cannot disable your own account")
	ErrNotFound           = errors.New("not found")
)

var validUsername = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{2,31}$`)

// normalizeUsername makes "Nico" and "nico " the same account.
func normalizeUsername(username string) string {
	return strings.ToLower(strings.TrimSpace(username))
}

func validatePassword(password string) error {
	if utf8.RuneCountInString(password) < minPasswordCharacters || len(password) > maxPasswordBytes {
		return ErrInvalidPassword
	}
	return nil
}
