package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/i18n"
)

const sessionLifetime = 30 * 24 * time.Hour

// DefaultPasswordCost makes hashing a password take a noticeable fraction of a
// second, which slows down anybody trying to guess passwords from a stolen
// database. Each step up doubles the time.
const DefaultPasswordCost = 12

// Account is a user together with the password hash, as it is stored.
type Account struct {
	User
	PasswordHash []byte
}

// LoginSession is stored for every logged-in browser.
type LoginSession struct {
	TokenHash string
	UserID    int64
	ExpiresAt time.Time
}

// Repository stores accounts and login sessions. Lookups that match nothing
// return ErrNotFound. Disabled users are never found.
type Repository interface {
	// CreateAccount ignores the given ID and returns the new one. It returns
	// ErrUsernameTaken when the username exists.
	CreateAccount(ctx context.Context, account Account) (int64, error)
	AccountByUsername(ctx context.Context, username string) (Account, error)
	SetUserLanguage(ctx context.Context, userID int64, language i18n.Language) error

	// Users returns all accounts by username, including disabled ones.
	Users(ctx context.Context) ([]UserDetails, error)

	// SetUserDisabled and SetPasswordHash also end the user's sessions. They
	// return ErrNotFound for an unknown user.
	SetUserDisabled(ctx context.Context, userID int64, disabled bool) error
	SetPasswordHash(ctx context.Context, userID int64, hash []byte) error

	CreateLoginSession(ctx context.Context, session LoginSession) error
	UserBySession(ctx context.Context, tokenHash string, now time.Time) (User, error)
	DeleteLoginSession(ctx context.Context, tokenHash string) error
	DeleteExpiredLoginSessions(ctx context.Context, now time.Time) error
}

// Service implements the account rules on top of a Repository.
type Service struct {
	repo         Repository
	now          func() time.Time
	passwordCost int
	decoyHash    []byte // see Login
}

// NewService returns a ready-to-use Service. Programs should pass
// DefaultPasswordCost; tests can pass bcrypt.MinCost to be fast.
func NewService(repo Repository, passwordCost int) (*Service, error) {
	decoy, err := bcrypt.GenerateFromPassword([]byte(rand.Text()), passwordCost)
	if err != nil {
		return nil, fmt.Errorf("prepare password hashing: %w", err)
	}
	return &Service{repo: repo, now: time.Now, passwordCost: passwordCost, decoyHash: decoy}, nil
}

// Register creates an account.
func (s *Service) Register(ctx context.Context, r Registration) (User, error) {
	user := User{Username: normalizeUsername(r.Username), Role: r.Role, Language: r.Language}
	if !validUsername.MatchString(user.Username) {
		return User{}, ErrInvalidUsername
	}
	hash, err := s.hashNewPassword(r.Password)
	if err != nil {
		return User{}, err
	}
	user.ID, err = s.repo.CreateAccount(ctx, Account{User: user, PasswordHash: hash})
	if err != nil {
		return User{}, fmt.Errorf("create account: %w", err)
	}
	return user, nil
}

// hashNewPassword checks a password that somebody wants to use from now on.
func (s *Service) hashNewPassword(password string) ([]byte, error) {
	if err := validatePassword(password); err != nil {
		return nil, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), s.passwordCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}
	return hash, nil
}

// Users returns all accounts, including disabled ones.
func (s *Service) Users(ctx context.Context) ([]UserDetails, error) {
	return s.repo.Users(ctx)
}

// SetDisabled locks an account out or lets it in again. Admins cannot disable
// themselves, so there is always one left.
func (s *Service) SetDisabled(ctx context.Context, admin User, userID int64, disabled bool) error {
	if disabled && userID == admin.ID {
		return ErrOwnAccount
	}
	return s.repo.SetUserDisabled(ctx, userID, disabled)
}

// ResetPassword gives a user a new password and logs them out everywhere.
func (s *Service) ResetPassword(ctx context.Context, userID int64, password string) error {
	hash, err := s.hashNewPassword(password)
	if err != nil {
		return err
	}
	return s.repo.SetPasswordHash(ctx, userID, hash)
}

// Session is what a browser needs to stay logged in.
type Session struct {
	Token     string
	ExpiresAt time.Time
}

// Login checks the credentials and starts a session. It returns
// ErrInvalidCredentials without saying which part was wrong.
func (s *Service) Login(ctx context.Context, username, password string) (Session, error) {
	account, err := s.repo.AccountByUsername(ctx, normalizeUsername(username))
	userExists := err == nil
	if err != nil && !errors.Is(err, ErrNotFound) {
		return Session{}, fmt.Errorf("find account: %w", err)
	}

	// Unknown usernames are compared with a decoy, so that they take as long
	// as known ones. Otherwise the response time would reveal who has an account.
	hash := s.decoyHash
	if userExists {
		hash = account.PasswordHash
	}
	passwordMatches := bcrypt.CompareHashAndPassword(hash, []byte(password)) == nil
	if !userExists || !passwordMatches {
		return Session{}, ErrInvalidCredentials
	}
	return s.startSession(ctx, account.ID)
}

func (s *Service) startSession(ctx context.Context, userID int64) (Session, error) {
	now := s.now()
	if err := s.repo.DeleteExpiredLoginSessions(ctx, now); err != nil {
		return Session{}, fmt.Errorf("delete expired sessions: %w", err)
	}
	session := Session{Token: rand.Text(), ExpiresAt: now.Add(sessionLifetime)}
	err := s.repo.CreateLoginSession(ctx, LoginSession{
		TokenHash: hashToken(session.Token),
		UserID:    userID,
		ExpiresAt: session.ExpiresAt,
	})
	if err != nil {
		return Session{}, fmt.Errorf("create session: %w", err)
	}
	return session, nil
}

// Authenticate returns the user a session token belongs to, or ErrNotFound.
func (s *Service) Authenticate(ctx context.Context, token string) (User, error) {
	return s.repo.UserBySession(ctx, hashToken(token), s.now())
}

// Logout ends the session with the given token.
func (s *Service) Logout(ctx context.Context, token string) error {
	return s.repo.DeleteLoginSession(ctx, hashToken(token))
}

// SetLanguage remembers the interface language a user prefers.
func (s *Service) SetLanguage(ctx context.Context, userID int64, language i18n.Language) error {
	return s.repo.SetUserLanguage(ctx, userID, language)
}

// hashToken protects sessions if the database leaks. A fast hash is enough
// here: unlike passwords, tokens are random and too long to guess.
func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
