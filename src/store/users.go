package store

import (
	"database/sql"
	"errors"
	"time"
)

// Roles stored in users.role. New accounts default to RoleUser; only
// RoleAdmin may add game data.
const (
	RoleUser  = "user"
	RoleAdmin = "admin"
)

// User is one account row.
type User struct {
	Username     string
	PasswordHash string
	Role         string
	TokenVersion int
	CreatedAt    time.Time
}

// ErrNoRows is returned by user lookups when the username does not exist.
var ErrNoRows = sql.ErrNoRows

// UserByUsername loads one account. It returns a nil pointer (and no error)
// when the username is unknown.
func (s *Store) UserByUsername(username string) (*User, error) {
	row := s.queryRow(`
		SELECT username, password_hash, role, token_version, created_at
		FROM users
		WHERE username = ?
	`, username)

	var user User
	err := row.Scan(&user.Username, &user.PasswordHash, &user.Role, &user.TokenVersion, &user.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// AddUser inserts an account with an already-hashed password and reports
// whether the row was written; the username is rejected when it is taken. An
// empty role defaults to RoleUser.
func (s *Store) AddUser(username, passwordHash, role string) (bool, error) {
	if role == "" {
		role = RoleUser
	}
	result, err := s.exec(`
		INSERT INTO users (username, password_hash, role, token_version)
		SELECT ?, ?, ?, 1
		WHERE NOT EXISTS (SELECT 1 FROM users WHERE username = ?)
	`, username, passwordHash, role, username)
	if err != nil {
		return false, err
	}
	return inserted(result)
}

// UpdateUserPassword replaces the password hash and bumps the token version so
// sessions issued for the previous password stop working. It returns the new
// token version.
func (s *Store) UpdateUserPassword(username, passwordHash string) (int, error) {
	tx, err := s.conn.DB.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	result, err := tx.Exec(s.rebind(
		"UPDATE users SET password_hash = ?, token_version = token_version + 1 WHERE username = ?"),
		passwordHash, username)
	if err != nil {
		return 0, err
	}
	written, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}
	if written != 1 {
		return 0, sql.ErrNoRows
	}

	var tokenVersion int
	row := tx.QueryRow(s.rebind("SELECT token_version FROM users WHERE username = ?"), username)
	if err := row.Scan(&tokenVersion); err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return tokenVersion, nil
}

// SettingValue reads one row from app_settings.
func (s *Store) SettingValue(key string) (string, bool, error) {
	row := s.queryRow("SELECT value FROM app_settings WHERE key = ?", key)

	var value string
	err := row.Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return value, true, nil
}

// EnsureSetting writes value for key only when the key is not present yet.
func (s *Store) EnsureSetting(key, value string) error {
	_, err := s.exec(`
		INSERT INTO app_settings (key, value)
		SELECT ?, ?
		WHERE NOT EXISTS (SELECT 1 FROM app_settings WHERE key = ?)
	`, key, value, key)
	return err
}
