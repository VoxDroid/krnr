// Package db provides SQLite initialization and schema migrations for krnr.
package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"

	"github.com/VoxDroid/krnr/internal/config"
)

var (
	dbPathFunc      = config.DBPath
	mkdirAllFunc    = os.MkdirAll
	sqlOpenFunc     = sql.Open
	applyMigrations = ApplyMigrations
)

// InitDB ensures the data directory exists, opens the SQLite database with
// WAL + foreign keys enabled, and applies embedded schema migrations.
func InitDB() (*sql.DB, error) {
	dbPath, err := dbPathFunc()
	if err != nil {
		return nil, err
	}
	if err := mkdirAllFunc(filepath.Dir(dbPath), 0o700); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}
	conn, err := sqlOpenFunc("sqlite", dbPath)
	if err != nil {
		return nil, err
	}
	conn.SetMaxOpenConns(1)

	_, _ = conn.Exec("PRAGMA busy_timeout = 5000")
	_, _ = conn.Exec("PRAGMA journal_mode = WAL")
	_, _ = conn.Exec("PRAGMA foreign_keys = ON")

	if err := applyMigrations(conn); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return conn, nil
}
