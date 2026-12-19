package exporter

import (
	"database/sql"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/VoxDroid/krnr/internal/config"
	dbpkg "github.com/VoxDroid/krnr/internal/db"
	"github.com/VoxDroid/krnr/internal/registry"
)

func TestExportDatabaseAndCommandSet(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv(config.EnvKRNRHome, tmp)

	conn, err := dbpkg.InitDB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	repo := registry.NewRepository(conn)
	desc := "Deploy workflow"
	aname := "Alice"
	aemail := "alice@example.com"
	id, err := repo.CreateCommandSet("deploy", &desc, &aname, &aemail, []string{"echo 1", "echo 2"})
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.AddTagToCommandSet(id, "prod"); err != nil {
		t.Fatal(err)
	}

	// Export full DB
	dbDst := filepath.Join(tmp, "out", "full.db")
	if err := ExportDatabase(dbDst); err != nil {
		t.Fatalf("ExportDatabase failed: %v", err)
	}
	if _, err := os.Stat(dbDst); err != nil {
		t.Fatalf("expected exported DB: %v", err)
	}

	// Export single set with authorship + tags
	setDst := filepath.Join(tmp, "out", "deploy.db")
	if err := ExportCommandSet(conn, "deploy", setDst); err != nil {
		t.Fatalf("ExportCommandSet failed: %v", err)
	}
	dstConn, err := sql.Open("sqlite", setDst)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = dstConn.Close() })
	dstRepo := registry.NewRepository(dstConn)
	got, err := dstRepo.GetCommandSetByName("deploy")
	if err != nil || got == nil || len(got.Commands) != 2 || len(got.Tags) != 1 || got.Tags[0] != "prod" || got.AuthorName.String != "Alice" {
		t.Fatalf("unexpected exported set: %+v err=%v", got, err)
	}
}

func TestExportErrorPaths(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv(config.EnvKRNRHome, tmp)
	conn, err := dbpkg.InitDB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	repo := registry.NewRepository(conn)
	if _, err := repo.CreateCommandSet("s1", nil, nil, nil, []string{"echo hi"}); err != nil {
		t.Fatal(err)
	}

	origPath, origMkdir, origOpen, origCreate, origCopy, origSQL := dbPathFunc, mkdirAll, openFile, createFile, ioCopy, sqlOpen
	t.Cleanup(func() {
		dbPathFunc, mkdirAll, openFile, createFile, ioCopy, sqlOpen = origPath, origMkdir, origOpen, origCreate, origCopy, origSQL
	})

	// ExportDatabase error branches
	dbPathFunc = func() (string, error) { return "", errors.New("path err") }
	if err := ExportDatabase(filepath.Join(tmp, "x.db")); err == nil {
		t.Fatal("expected dbPath error")
	}
	dbPathFunc = origPath

	openFile = func(string) (*os.File, error) { return nil, errors.New("open err") }
	if err := ExportDatabase(filepath.Join(tmp, "x.db")); err == nil {
		t.Fatal("expected open error")
	}
	openFile = origOpen

	mkdirAll = func(string, os.FileMode) error { return errors.New("mkdir err") }
	if err := ExportDatabase(filepath.Join(tmp, "x.db")); err == nil {
		t.Fatal("expected mkdir error")
	}
	if err := ExportCommandSet(conn, "s1", filepath.Join(tmp, "x.db")); err == nil {
		t.Fatal("expected ExportCommandSet mkdir error")
	}
	mkdirAll = origMkdir

	createFile = func(string) (*os.File, error) { return nil, errors.New("create err") }
	if err := ExportDatabase(filepath.Join(tmp, "x.db")); err == nil {
		t.Fatal("expected create error")
	}
	createFile = origCreate

	ioCopy = func(io.Writer, io.Reader) (int64, error) { return 0, errors.New("copy err") }
	if err := ExportDatabase(filepath.Join(tmp, "x.db")); err == nil {
		t.Fatal("expected copy error")
	}
	ioCopy = origCopy

	// ExportCommandSet error branches
	if err := ExportCommandSet(conn, "nonexistent", filepath.Join(tmp, "x.db")); err == nil {
		t.Fatal("expected missing set error")
	}

	sqlOpen = func(string, string) (*sql.DB, error) { return nil, errors.New("sql open err") }
	if err := ExportCommandSet(conn, "s1", filepath.Join(tmp, "x.db")); err == nil {
		t.Fatal("expected sqlOpen error")
	}
	sqlOpen = origSQL

	// ApplyMigrations failure (destination path is a directory)
	if err := ExportCommandSet(conn, "s1", tmp); err == nil {
		t.Fatal("expected apply migrations error on dir dst")
	}

	// fetchExportedSet commands query failure (missing commands table)
	badSrc, _ := sql.Open("sqlite", ":memory:")
	t.Cleanup(func() { _ = badSrc.Close() })
	_, _ = badSrc.Exec(`CREATE TABLE command_sets (id INTEGER PRIMARY KEY, name TEXT, description TEXT, author_name TEXT, author_email TEXT, created_at TEXT, last_run TEXT);
		INSERT INTO command_sets (name, created_at) VALUES ('s1', '2026-01-01');`)
	if _, err := fetchExportedSet(badSrc, "s1"); err == nil {
		t.Fatal("expected commands query error")
	}

	// populateDestination insert command_set and insert command errors
	closedDst, _ := sql.Open("sqlite", ":memory:")
	_ = closedDst.Close()
	if err := populateDestination(closedDst, exportedSet{Name: "a"}); err == nil {
		t.Fatal("expected insert command_set error on closed dst")
	}

	noCmdTbl, _ := sql.Open("sqlite", ":memory:")
	t.Cleanup(func() { _ = noCmdTbl.Close() })
	_, _ = noCmdTbl.Exec(`CREATE TABLE command_sets (id INTEGER PRIMARY KEY, name TEXT, description TEXT, author_name TEXT, author_email TEXT, created_at TEXT, last_run TEXT);`)
	if err := populateDestination(noCmdTbl, exportedSet{Name: "a", CreatedAt: "2026-01-01", Commands: []string{"echo 1"}}); err == nil {
		t.Fatal("expected insert command error when commands table missing")
	}
}

func TestExportDatabaseSameFileRejected(t *testing.T) {
	tmp := t.TempDir()
	dbFile := filepath.Join(tmp, "krnr.db")
	t.Setenv(config.EnvKRNRDB, dbFile)
	conn, err := dbpkg.InitDB()
	if err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()
	if err := ExportDatabase(dbFile); err == nil {
		t.Fatal("expected SameFile error when exporting DB onto itself")
	}
}
