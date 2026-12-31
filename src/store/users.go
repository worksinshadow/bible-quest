package store

import (
	"database/sql"
	"errors"
	"strings"
	"time"
)

// Roles stored in users.role. New accounts default to RoleUser. Moderators
// may manage game data; only admins may manage accounts.
const (
	RoleUser      = "user"
	RoleModerator = "moderator"
	RoleAdmin     = "admin"
)

// roleRanks orders the roles from least to most privileged. Unknown roles
// rank lowest, so an unexpected value can never grant extra access.
var roleRanks = map[string]int{
	RoleUser:      0,
	RoleModerator: 1,
	RoleAdmin:     2,
}

// RoleAtLeast reports whether role meets or exceeds minimum.
func RoleAtLeast(role, minimum string) bool {
	return roleRanks[role] >= roleRanks[minimum]
}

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
	return rowWritten(result)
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

// UserList returns accounts ordered by username. A non-empty search term
// keeps only usernames containing it, matched case-insensitively.
func (s *Store) UserList(search string) ([]User, error) {
	query := "SELECT username, password_hash, role, token_version, created_at FROM users"
	args := []any{}
	if term := strings.TrimSpace(search); term != "" {
		query += " WHERE LOWER(username) LIKE ?"
		args = append(args, "%"+strings.ToLower(term)+"%")
	}
	query += " ORDER BY username"

	rows, err := s.query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]User, 0)
	for rows.Next() {
		var user User
		if err := rows.Scan(&user.Username, &user.PasswordHash, &user.Role, &user.TokenVersion, &user.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, rows.Err()
}

// SetUserRole replaces an account's role and reports whether the account
// exists. Roles are checked by the callers; this only writes.
func (s *Store) SetUserRole(username, role string) (bool, error) {
	result, err := s.exec("UPDATE users SET role = ? WHERE username = ?", role, username)
	if err != nil {
		return false, err
	}
	return rowWritten(result)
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
