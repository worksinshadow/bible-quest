package store

import (
	"fmt"
	"io/fs"
	"log"
	"path"
	"sort"
	"strings"
	"time"
)

// Migrate applies every *.sql file in dir (read from fsys) that has not run
// yet. Files run in sorted filename order, each inside a single transaction,
// and are recorded in the migrations table by file name — the same table the
// constellation migrate command uses, so both tools can share a database.
//
// Migration files must be idempotent (CREATE TABLE IF NOT EXISTS, INSERT ...
// WHERE NOT EXISTS) so re-running one after a crash or with a second runner is
// harmless.
func (s *Store) Migrate(fsys fs.FS, dir string) error {
	if err := s.ensureMigrationsTable(); err != nil {
		return err
	}

	applied, err := s.appliedMigrations()
	if err != nil {
		return err
	}

	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return fmt.Errorf("read migration directory %s: %w", dir, err)
	}

	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		names = append(names, entry.Name())
	}
	sort.Strings(names)

	for _, name := range names {
		if applied[name] {
			continue
		}

		content, err := fs.ReadFile(fsys, path.Join(dir, name))
		if err != nil {
			return fmt.Errorf("read migration %s: %w", name, err)
		}

		statements := splitSQLStatements(string(content))
		if len(statements) == 0 {
			log.Printf("migration %s has no statements; skipping", name)
			continue
		}

		if err := s.applyMigration(name, statements); err != nil {
			return fmt.Errorf("migration %s: %w", name, err)
		}
		log.Printf("applied migration %s", name)
	}

	return nil
}

func (s *Store) ensureMigrationsTable() error {
	_, err := s.exec(`CREATE TABLE IF NOT EXISTS migrations (
		name TEXT PRIMARY KEY,
		executed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)`)
	return err
}

func (s *Store) appliedMigrations() (map[string]bool, error) {
	rows, err := s.query("SELECT name FROM migrations")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	applied := make(map[string]bool)
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		applied[name] = true
	}
	return applied, rows.Err()
}

func (s *Store) applyMigration(name string, statements []string) error {
	tx, err := s.conn.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, statement := range statements {
		if _, err := tx.Exec(statement); err != nil {
			return err
		}
	}

	if _, err := tx.Exec(s.rebind("INSERT INTO migrations (name, executed_at) VALUES (?, ?)"),
		name, time.Now().UTC()); err != nil {
		return err
	}
	return tx.Commit()
}

// splitSQLStatements splits a SQL script into individual statements, ignoring
// semicolons inside string literals, quoted identifiers, and comments. It
// mirrors the behaviour of the constellation migrate command.
func splitSQLStatements(content string) []string {
	var statements []string
	var current strings.Builder
	var quote rune
	lineComment := false
	blockComment := false

	runes := []rune(content)
	for i := 0; i < len(runes); i++ {
		char := runes[i]
		var next rune
		if i+1 < len(runes) {
			next = runes[i+1]
		}

		switch {
		case lineComment:
			if char == '\n' {
				lineComment = false
				current.WriteRune(char)
			}
		case blockComment:
			if char == '*' && next == '/' {
				current.WriteString("*/")
				blockComment = false
				i++
			}
		case quote != 0:
			current.WriteRune(char)
			if char == quote {
				if quote == '\'' && next == '\'' {
					current.WriteRune(next)
					i++
					continue
				}
				quote = 0
			}
		case char == '-' && next == '-':
			lineComment = true
			current.WriteString("--")
			i++
		case char == '/' && next == '*':
			blockComment = true
			current.WriteString("/*")
			i++
		case char == '\'' || char == '"':
			quote = char
			current.WriteRune(char)
		case char == ';':
			if statement := trimStatement(current.String()); statement != "" {
				statements = append(statements, statement)
			}
			current.Reset()
		default:
			current.WriteRune(char)
		}
	}
	if statement := trimStatement(current.String()); statement != "" {
		statements = append(statements, statement)
	}
	return statements
}

func trimStatement(statement string) string {
	statement = strings.TrimSpace(statement)
	// Drop leading comment-only lines so statements start with SQL keywords.
	for {
		lines := strings.SplitN(statement, "\n", 2)
		trimmed := strings.TrimSpace(lines[0])
		if trimmed == "" || strings.HasPrefix(trimmed, "--") {
			if len(lines) == 1 {
				return ""
			}
			statement = strings.TrimSpace(lines[1])
			continue
		}
		return statement
	}
}
