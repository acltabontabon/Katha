package sqlite

import (
	"database/sql"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// DB wraps a SQLite connection opened at a fixed app-data path.
type DB struct {
	sql  *sql.DB
	path string
}

// OpenKathaDB opens (and creates) the SQLite database file at path.
func OpenKathaDB(path string) (*DB, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	dsn := "file:" + filepath.ToSlash(abs) +
		"?_pragma=journal_mode(WAL)&_pragma=foreign_keys(on)&_pragma=busy_timeout(5000)"
	conn, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	conn.SetMaxOpenConns(1)
	return &DB{sql: conn, path: path}, nil
}

// Path returns the filesystem path of the database file.
func (d *DB) Path() string {
	return d.path
}

// Conn returns the underlying *sql.DB.
func (d *DB) Conn() *sql.DB {
	return d.sql
}

// Close closes the database.
func (d *DB) Close() error {
	if d.sql == nil {
		return nil
	}
	return d.sql.Close()
}
