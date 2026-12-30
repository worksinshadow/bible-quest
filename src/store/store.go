// Package store reads and writes the Bible Quest database: user accounts and
// the game data that used to live in src/lib. It is built on the
// constellation db package, which brings its own PostgreSQL (pgx), SQLite, and
// MySQL drivers, so no extra database dependency is needed here.
package store

import (
	"database/sql"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	constdb "github.com/RyannKim327/constellation/db"
	"github.com/RyannKim327/constellation/schema"
)

// Store wraps one database connection pool.
type Store struct {
	conn *constdb.DB
}

// Open connects to the database configured with constellation.SetDatabase.
func Open() (*Store, error) {
	conn, err := constdb.Open()
	if err != nil {
		return nil, err
	}
	return newStore(conn), nil
}

// OpenDSN connects to the database described by dsn, such as a
// "postgres://user:pass@host:port/dbname?sslmode=require" URL.
func OpenDSN(dsn string) (*Store, error) {
	conn, err := constdb.OpenDSN(dsn)
	if err != nil {
		return nil, err
	}
	return newStore(conn), nil
}

func newStore(conn *constdb.DB) *Store {
	conn.DB.SetMaxOpenConns(8)
	conn.DB.SetMaxIdleConns(4)
	conn.DB.SetConnMaxLifetime(30 * time.Minute)
	return &Store{conn: conn}
}

// Close releases the connection pool.
func (s *Store) Close() error {
	return s.conn.Close()
}

// DB exposes the underlying *sql.DB for transactions and ad-hoc statements.
func (s *Store) DB() *sql.DB {
	return s.conn.DB
}

// query runs a statement whose placeholders are written as "?". They are
// rebound to "$1", "$2", ... on PostgreSQL automatically.
func (s *Store) query(query string, args ...any) (*sql.Rows, error) {
	return s.conn.Query(s.rebind(query), args...)
}

// queryRow runs a statement that returns at most one row.
func (s *Store) queryRow(query string, args ...any) *sql.Row {
	return s.conn.QueryRow(s.rebind(query), args...)
}

// exec runs a statement that returns no rows.
func (s *Store) exec(query string, args ...any) (sql.Result, error) {
	return s.conn.Exec(s.rebind(query), args...)
}

var defaultStore atomic.Pointer[Store]

// SetDefault records the store that handlers use when no store is passed in.
// main calls it once after the migrations have run; tests call it with a
// seeded in-memory database.
func SetDefault(s *Store) {
	defaultStore.Store(s)
}

// Default returns the default store, or nil when no database is configured.
func Default() *Store {
	return defaultStore.Load()
}

// rebind converts "?" placeholders into "$1", "$2", ... for PostgreSQL while
// leaving question marks inside string literals untouched. Other dialects keep
// the "?" placeholders as they are. Statements written by this package never
// contain "?" inside literals, but the scan is kept as a safety net.
func (s *Store) rebind(query string) string {
	if s.conn.Dialect != schema.Postgres || !strings.Contains(query, "?") {
		return query
	}

	var out strings.Builder
	var quote byte
	index := 0
	for i := 0; i < len(query); i++ {
		char := query[i]
		switch {
		case quote != 0:
			out.WriteByte(char)
			if char == quote {
				quote = 0
			}
		case char == '\'':
			quote = char
			out.WriteByte(char)
		case char == '?':
			index++
			out.WriteByte('$')
			out.WriteString(strconv.Itoa(index))
		default:
			out.WriteByte(char)
		}
	}
	return out.String()
}
