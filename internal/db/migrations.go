package db

import (
	"database/sql"
	_ "embed"
	"fmt"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schemaSQL string

// ApplyMigrations applies the embedded schema SQL and ensures upgraded columns
// and trimmed-name invariants hold on existing databases.
var ensureColumnsFunc = ensureCommandSetColumns

func ApplyMigrations(conn *sql.DB) error {
	if _, err := conn.Exec(schemaSQL); err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}
	if err := ensureColumnsFunc(conn); err != nil {
		return err
	}
	var cnt int
	_ = conn.QueryRow("SELECT count(*) FROM command_sets WHERE trim(name) = '' OR name IS NULL").Scan(&cnt)
	if cnt > 0 {
		return fmt.Errorf("apply migrations: found %d command_sets with empty trimmed names; please remove or fix them before starting", cnt)
	}
	return nil
}

func ensureCommandSetColumns(conn *sql.DB) error {
	rows, err := conn.Query("PRAGMA table_info(command_sets)")
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	cols := map[string]bool{}
	for rows.Next() {
		var cid, notnull, pk int
		var name, ctype string
		var dflt any
		_ = rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk)
		cols[name] = true
	}
	for _, col := range []string{"author_name", "author_email"} {
		if !cols[col] {
			_, _ = conn.Exec("ALTER TABLE command_sets ADD COLUMN " + col + " TEXT")
		}
	}
	return nil
}
