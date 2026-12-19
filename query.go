package kumo

import "database/sql"

// Query executes a SQL query against the database. Pass values as args
// (placeholders "?") rather than building them into the string.
func (db *Database) Query(query string, args ...any) Rows {
	if db == nil || db.db == nil {
		return Rows{err: errDatabaseNotInitialized}
	}

	rows, err := db.db.Query(query, args...)
	return Rows{rows: rows, err: err}
}

// Exec runs a statement that returns no rows (CREATE, INSERT, UPDATE, DELETE).
func (db *Database) Exec(query string, args ...any) (sql.Result, error) {
	if db == nil || db.db == nil {
		return nil, errDatabaseNotInitialized
	}
	return db.db.Exec(query, args...)
}
