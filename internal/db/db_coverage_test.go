package db

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/VoxDroid/krnr/internal/config"
)

func TestInitDBErrorPaths(t *testing.T) {
	origPath, origMkdir, origOpen, origMig := dbPathFunc, mkdirAllFunc, sqlOpenFunc, applyMigrations
	t.Cleanup(func() {
		dbPathFunc, mkdirAllFunc, sqlOpenFunc, applyMigrations = origPath, origMkdir, origOpen, origMig
	})

	dbPathFunc = func() (string, error) { return "", errors.New("path err") }
	if _, err := InitDB(); err == nil {
		t.Fatal("expected dbPath error")
	}
	dbPathFunc = origPath

	t.Setenv(config.EnvKRNRHome, t.TempDir())
	mkdirAllFunc = func(string, os.FileMode) error { return errors.New("mkdir err") }
	if _, err := InitDB(); err == nil {
		t.Fatal("expected mkdir error")
	}
	mkdirAllFunc = origMkdir

	sqlOpenFunc = func(string, string) (*sql.DB, error) { return nil, errors.New("open err") }
	if _, err := InitDB(); err == nil {
		t.Fatal("expected sql.Open error")
	}
	sqlOpenFunc = origOpen

	applyMigrations = func(*sql.DB) error { return errors.New("mig err") }
	if _, err := InitDB(); err == nil {
		t.Fatal("expected ApplyMigrations error")
	}
}

func TestApplyMigrationsEdgeCases(t *testing.T) {
	// Closed DB triggers Exec error
	closedDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	_ = closedDB.Close()
	if err := ApplyMigrations(closedDB); err == nil {
		t.Fatal("expected error on closed DB")
	}
	if err := ensureCommandSetColumns(closedDB); err == nil {
		t.Fatal("expected ensureCommandSetColumns error on closed DB")
	}

	// Legacy DB with empty trimmed name fails validation
	p1 := filepath.Join(t.TempDir(), "empty.db")
	c1, err := sql.Open("sqlite", p1)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c1.Close() })
	_, err = c1.Exec(`CREATE TABLE command_sets (id INTEGER PRIMARY KEY, name TEXT, description TEXT, created_at DATETIME NOT NULL, last_run DATETIME);
		INSERT INTO command_sets (name, created_at) VALUES ('   ', '2026-01-01');`)
	if err != nil {
		t.Fatal(err)
	}
	if err := ApplyMigrations(c1); err == nil {
		t.Fatal("expected empty trimmed name error")
	}

	// Legacy DB with duplicate trimmed names fails validation
	p2 := filepath.Join(t.TempDir(), "dupes.db")
	c2, err := sql.Open("sqlite", p2)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c2.Close() })
	_, err = c2.Exec(`CREATE TABLE command_sets (id INTEGER PRIMARY KEY, name TEXT, description TEXT, created_at DATETIME NOT NULL, last_run DATETIME);
		INSERT INTO command_sets (name, created_at) VALUES ('dup', '2026-01-01'), (' dup ', '2026-01-01');`)
	if err != nil {
		t.Fatal(err)
	}
	// Note: schema.sql creates unique index on trim(name) which fails first on dupes
	if err := ApplyMigrations(c2); err == nil {
		t.Fatal("expected duplicate trimmed name error")
	}
}

func TestApplyMigrationsEnsureColumnsError(t *testing.T) {
	orig := ensureColumnsFunc
	t.Cleanup(func() { ensureColumnsFunc = orig })
	ensureColumnsFunc = func(*sql.DB) error { return errors.New("alter err") }

	c, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	if err := ApplyMigrations(c); err == nil {
		t.Fatal("expected ensureColumns error")
	}
}
