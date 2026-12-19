package kumo

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

// Database wraps a sql.DB connection.
type Database struct {
	db *sql.DB
}

// New creates a sqlite database connection using the modernc driver.
func NewDatabase() *Database {
	db, err := Open("kumo.db")
	if err != nil {
		panic(err)
	}
	return db
}

// Open opens (or creates) the sqlite database at path, with foreign keys on
// and a busy timeout so a second request waits instead of failing.
func Open(path string) (*Database, error) {
	conn, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	conn.SetMaxOpenConns(1) // sqlite has one writer; one connection keeps it simple
	if err := conn.Ping(); err != nil {
		conn.Close()
		return nil, err
	}
	return &Database{db: conn}, nil
}

// Close closes the underlying DB connection.
func (db *Database) Close() error {
	if db == nil || db.db == nil {
		return nil
	}
	return db.db.Close()
}
