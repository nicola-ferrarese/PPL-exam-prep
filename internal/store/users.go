package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/nicola-ferrarese/PPL-exam-prep/internal/auth"
	"github.com/nicola-ferrarese/PPL-exam-prep/internal/i18n"
)

var _ auth.Repository = (*Store)(nil)

// CreateAccount implements auth.Repository.
func (s *Store) CreateAccount(ctx context.Context, a auth.Account) (int64, error) {
	const insert = `
		INSERT INTO users (username, password_hash, role, language)
		VALUES (?, ?, ?, ?)
		ON CONFLICT (username) DO NOTHING
		RETURNING id`
	var id int64
	err := s.db.QueryRowContext(ctx, insert, a.Username, a.PasswordHash, a.Role, a.Language).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) { // DO NOTHING returns no row
		return 0, auth.ErrUsernameTaken
	}
	return id, err
}

// AccountByUsername implements auth.Repository.
func (s *Store) AccountByUsername(ctx context.Context, username string) (auth.Account, error) {
	const query = `
		SELECT id, username, role, language, password_hash
		FROM users
		WHERE username = ? AND disabled_at IS NULL`
	var a auth.Account
	err := s.db.QueryRowContext(ctx, query, username).
		Scan(&a.ID, &a.Username, &a.Role, &a.Language, &a.PasswordHash)
	return a, noRowsAs(auth.ErrNotFound, err)
}

// SetUserLanguage implements auth.Repository.
func (s *Store) SetUserLanguage(ctx context.Context, userID int64, language i18n.Language) error {
	_, err := s.db.ExecContext(ctx, `UPDATE users SET language = ? WHERE id = ?`, language, userID)
	return err
}

// CreateLoginSession implements auth.Repository.
func (s *Store) CreateLoginSession(ctx context.Context, session auth.LoginSession) error {
	const insert = `INSERT INTO login_sessions (token_hash, user_id, expires_at) VALUES (?, ?, ?)`
	_, err := s.db.ExecContext(ctx, insert, session.TokenHash, session.UserID, session.ExpiresAt.Unix())
	return err
}

// UserBySession implements auth.Repository.
func (s *Store) UserBySession(ctx context.Context, tokenHash string, now time.Time) (auth.User, error) {
	const query = `
		SELECT u.id, u.username, u.role, u.language
		FROM login_sessions s
		JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = ? AND s.expires_at > ? AND u.disabled_at IS NULL`
	var u auth.User
	err := s.db.QueryRowContext(ctx, query, tokenHash, now.Unix()).
		Scan(&u.ID, &u.Username, &u.Role, &u.Language)
	return u, noRowsAs(auth.ErrNotFound, err)
}

// DeleteLoginSession implements auth.Repository.
func (s *Store) DeleteLoginSession(ctx context.Context, tokenHash string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM login_sessions WHERE token_hash = ?`, tokenHash)
	return err
}

// DeleteExpiredLoginSessions implements auth.Repository.
func (s *Store) DeleteExpiredLoginSessions(ctx context.Context, now time.Time) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM login_sessions WHERE expires_at <= ?`, now.Unix())
	return err
}

// noRowsAs replaces the database's "no rows" with an error of the domain, so
// that callers do not depend on database/sql.
func noRowsAs(replacement, err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return replacement
	}
	return err
}
