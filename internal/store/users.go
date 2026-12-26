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

// Users implements auth.Repository.
func (s *Store) Users(ctx context.Context) ([]auth.UserDetails, error) {
	const query = `
		SELECT id, username, role, language, created_at, disabled_at IS NOT NULL
		FROM users
		ORDER BY username`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []auth.UserDetails
	for rows.Next() {
		var u auth.UserDetails
		var createdAt int64
		if err := rows.Scan(&u.ID, &u.Username, &u.Role, &u.Language, &createdAt, &u.Disabled); err != nil {
			return nil, err
		}
		u.CreatedAt = time.Unix(createdAt, 0)
		users = append(users, u)
	}
	return users, rows.Err()
}

// SetUserDisabled implements auth.Repository.
func (s *Store) SetUserDisabled(ctx context.Context, userID int64, disabled bool) error {
	return s.updateUserAndLogOut(ctx, userID,
		`UPDATE users SET disabled_at = CASE WHEN ? THEN unixepoch() END WHERE id = ?`, disabled)
}

// SetPasswordHash implements auth.Repository.
func (s *Store) SetPasswordHash(ctx context.Context, userID int64, hash []byte) error {
	return s.updateUserAndLogOut(ctx, userID, `UPDATE users SET password_hash = ? WHERE id = ?`, hash)
}

// updateUserAndLogOut runs an update with the parameters value and user ID,
// and ends all sessions of that user.
func (s *Store) updateUserAndLogOut(ctx context.Context, userID int64, update string, value any) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, update, value, userID)
	if err != nil {
		return err
	}
	updated, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if updated == 0 {
		return auth.ErrNotFound
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM login_sessions WHERE user_id = ?`, userID); err != nil {
		return err
	}
	return tx.Commit()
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
