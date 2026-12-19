package importer

import (
	"database/sql"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/VoxDroid/krnr/internal/config"
	dbpkg "github.com/VoxDroid/krnr/internal/db"
	"github.com/VoxDroid/krnr/internal/exporter"
	"github.com/VoxDroid/krnr/internal/registry"
)

func makeExportedFile(t *testing.T, dir, name string, cmds []string, tag string) string {
	t.Helper()
	srcHome := filepath.Join(dir, "src_"+name)
	t.Setenv(config.EnvKRNRHome, srcHome)
	conn, err := dbpkg.InitDB()
	requireNoErr(t, err, "unexpected error")
	defer func() { _ = conn.Close() }()
	repo := registry.NewRepository(conn)
	desc := "desc"
	aname := "Bob"
	aemail := "bob@example.com"
	id, err := repo.CreateCommandSet(name, &desc, &aname, &aemail, cmds)
	requireNoErr(t, err, "unexpected error")
	_, _ = conn.Exec("UPDATE command_sets SET last_run = '2026-01-01T00:00:00Z' WHERE id = ?", id)
	if tag != "" {
		if err := repo.AddTagToCommandSet(id, tag); err != nil {
			t.Fatal(err)
		}
	}
	dst := filepath.Join(dir, name+".db")
	requireNoErr(t, exporter.ExportCommandSet(conn, name, dst), "unexpected error")
	return dst
}

func TestImportPoliciesAndDatabase(t *testing.T) {
	tmp := t.TempDir()
	expFile := makeExportedFile(t, tmp, "deploy", []string{"echo 1", "echo 2"}, "prod")

	// Point active DB to fresh home
	dstHome := filepath.Join(tmp, "dst")
	t.Setenv(config.EnvKRNRHome, dstHome)

	// ImportDatabase into non-existent destination succeeds
	requireNoErr(t, ImportDatabase(expFile, false, ImportOptions{}), "unexpected error")
	// Existing DB without overwrite or OnConflict fails
	requireErr(t, ImportDatabase(expFile, false, ImportOptions{}), "expected error")
	// Existing DB without overwrite but with OnConflict delegates to ImportCommandSet (skip)
	requireNoErr(t, ImportDatabase(expFile, false, ImportOptions{OnConflict: "skip"}), "unexpected error")
	// Overwrite replaces DB
	requireNoErr(t, ImportDatabase(expFile, true, ImportOptions{}), "unexpected error")

	// Rename (default policy) creates deploy-import-1 and deploy-import-2
	requireNoErr(t, ImportCommandSet(expFile, ImportOptions{}), "unexpected error")
	requireNoErr(t, ImportCommandSet(expFile, ImportOptions{OnConflict: "rename"}), "unexpected error")

	// Overwrite single set
	expFile2 := makeExportedFile(t, filepath.Join(tmp, "v2"), "deploy", []string{"echo 2", "echo 3"}, "release")
	t.Setenv(config.EnvKRNRHome, dstHome)
	requireNoErr(t, ImportCommandSet(expFile2, ImportOptions{OnConflict: "overwrite"}), "unexpected error")

	// Merge with dedupe=true and dedupe=false
	requireNoErr(t, ImportCommandSet(expFile, ImportOptions{OnConflict: "merge", Dedupe: true}), "unexpected error")
	requireNoErr(t, ImportCommandSet(expFile, ImportOptions{OnConflict: "merge", Dedupe: false}), "unexpected error")

	// Verify legacy DB without author columns imports cleanly
	legacyPath := filepath.Join(tmp, "legacy.db")
	lc, _ := sql.Open("sqlite", legacyPath)
	_, _ = lc.Exec(`CREATE TABLE command_sets (id INTEGER PRIMARY KEY, name TEXT, description TEXT, created_at TEXT, last_run TEXT);
		CREATE TABLE commands (id INTEGER PRIMARY KEY, command_set_id INTEGER, position INTEGER, command TEXT);
		INSERT INTO command_sets (id, name, description, created_at) VALUES (1, 'legacy-set', 'old', '2025-01-01');
		INSERT INTO commands (command_set_id, position, command) VALUES (1, 1, 'echo legacy');`)
	_ = lc.Close()
	requireNoErr(t, ImportCommandSet(legacyPath, ImportOptions{OnConflict: "rename"}), "unexpected error")
}

func TestImportErrorPaths(t *testing.T) {
	tmp := t.TempDir()
	expFile := makeExportedFile(t, tmp, "s1", []string{"echo 1"}, "")
	dstHome := filepath.Join(tmp, "dst")
	t.Setenv(config.EnvKRNRHome, dstHome)

	requireErr(t, ImportCommandSet(expFile, ImportOptions{OnConflict: "invalid"}), "expected error")

	// Invalid source DB (no command_sets table)
	badDB := filepath.Join(tmp, "bad.db")
	bc, _ := sql.Open("sqlite", badDB)
	_, _ = bc.Exec("CREATE TABLE other (id INT)")
	_ = bc.Close()
	requireErr(t, ImportDatabase(badDB, true, ImportOptions{}), "expected error")
	requireErr(t, ImportCommandSet(badDB, ImportOptions{}), "expected error")

	// Missing commands table in source
	noCmdDB := filepath.Join(tmp, "nocmd.db")
	nc, _ := sql.Open("sqlite", noCmdDB)
	_, _ = nc.Exec(`CREATE TABLE command_sets (id INTEGER PRIMARY KEY, name TEXT, description TEXT, created_at TEXT, last_run TEXT);
		INSERT INTO command_sets (id, name, created_at) VALUES (1, 'x', '2026-01-01');`)
	_ = nc.Close()
	requireErr(t, ImportCommandSet(noCmdDB, ImportOptions{}), "expected error")

	// Injectable I/O error branches
	origPath, origInit, origOpen, origCreate, origMkdir, origCopy, origSQL := dbPathFunc, initDBFunc, openFile, createFile, mkdirAll, ioCopy, sqlOpen
	t.Cleanup(func() {
		dbPathFunc, initDBFunc, openFile, createFile, mkdirAll, ioCopy, sqlOpen = origPath, origInit, origOpen, origCreate, origMkdir, origCopy, origSQL
	})

	dbPathFunc = func() (string, error) { return "", errors.New("path err") }
	requireErr(t, ImportDatabase(expFile, true, ImportOptions{}), "expected error")
	dbPathFunc = origPath

	sqlOpen = func(string, string) (*sql.DB, error) { return nil, errors.New("sql err") }
	requireErr(t, ImportDatabase(expFile, true, ImportOptions{}), "expected error")
	requireErr(t, ImportCommandSet(expFile, ImportOptions{}), "expected error")
	sqlOpen = origSQL

	openFile = func(string) (*os.File, error) { return nil, errors.New("open err") }
	requireErr(t, ImportDatabase(expFile, true, ImportOptions{}), "expected error")
	openFile = origOpen

	mkdirAll = func(string, os.FileMode) error { return errors.New("mkdir err") }
	requireErr(t, ImportDatabase(expFile, true, ImportOptions{}), "expected error")
	mkdirAll = origMkdir

	createFile = func(string) (*os.File, error) { return nil, errors.New("create err") }
	requireErr(t, ImportDatabase(expFile, true, ImportOptions{}), "expected error")
	createFile = origCreate

	ioCopy = func(io.Writer, io.Reader) (int64, error) { return 0, errors.New("copy err") }
	requireErr(t, ImportDatabase(expFile, true, ImportOptions{}), "expected error")
	ioCopy = origCopy

	initDBFunc = func() (*sql.DB, error) { return nil, errors.New("init err") }
	requireErr(t, ImportCommandSet(expFile, ImportOptions{}), "expected error")
	initDBFunc = origInit

	// Destination closed DB triggers applyImportItem error paths (insert, overwrite delete, merge replace)
	closedDst, _ := sql.Open("sqlite", ":memory:")
	_ = closedDst.Close()
	repo := registry.NewRepository(closedDst)
	requireErr(t, insertSet(closedDst, repo, "a", srcRow{}), "expected error")
	requireErr(t, applyImportItem(closedDst, repo, srcRow{name: "a"}, "rename", false), "expected error")

	// Trigger overwrite & merge error paths using a real DB whose commands table is dropped
	liveConn, _ := dbpkg.InitDB()
	t.Cleanup(func() { _ = liveConn.Close() })
	liveRepo := registry.NewRepository(liveConn)
	_, _ = liveRepo.CreateCommandSet("target", nil, nil, nil, []string{"echo 1"})
	_, _ = liveConn.Exec("DROP TABLE commands")
	requireErr(t, applyImportItem(liveConn, liveRepo, srcRow{name: "target", commands: []string{"echo 2"}}, "merge", false), "expected error")
	requireErr(t, applyImportItem(liveConn, liveRepo, srcRow{name: "target", commands: []string{"echo 2"}}, "overwrite", false), "expected error")
}

func TestImportCommandSetApplyError(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv(config.EnvKRNRHome, filepath.Join(tmp, "dst"))
	badNameDB := filepath.Join(tmp, "badname.db")
	c, _ := sql.Open("sqlite", badNameDB)
	_, _ = c.Exec(`CREATE TABLE command_sets (id INTEGER PRIMARY KEY, name TEXT, description TEXT, created_at TEXT, last_run TEXT);
		CREATE TABLE commands (id INTEGER PRIMARY KEY, command_set_id INTEGER, position INTEGER, command TEXT);
		INSERT INTO command_sets (id, name, created_at) VALUES (1, '   ', '2026-01-01');`)
	_ = c.Close()
	requireErr(t, ImportCommandSet(badNameDB, ImportOptions{OnConflict: "rename"}), "expected error")

	// Trigger overwrite DeleteCommandSet error when existing exists using a BEFORE DELETE trigger
	liveConn, _ := dbpkg.InitDB()
	t.Cleanup(func() { _ = liveConn.Close() })
	liveRepo := registry.NewRepository(liveConn)
	_, _ = liveRepo.CreateCommandSet("ovr", nil, nil, nil, []string{"echo 1"})
	_, _ = liveConn.Exec("CREATE TRIGGER block_del BEFORE DELETE ON command_sets BEGIN SELECT RAISE(ABORT, 'blocked'); END;")
	requireErr(t, applyImportItem(liveConn, liveRepo, srcRow{name: "ovr", commands: []string{"echo 2"}}, "overwrite", false), "expected error")
	_, _ = liveConn.Exec("CREATE TRIGGER block_cmd_del BEFORE DELETE ON commands BEGIN SELECT RAISE(ABORT, 'blocked'); END;")
	requireErr(t, applyImportItem(liveConn, liveRepo, srcRow{name: "ovr", commands: []string{"echo 2"}}, "merge", false), "expected error")
}

func TestImportDatabaseSameFileAndInvalidSource(t *testing.T) {
	tmp := t.TempDir()
	dbFile := filepath.Join(tmp, "krnr.db")
	t.Setenv(config.EnvKRNRDB, dbFile)
	conn, err := dbpkg.InitDB()
	requireNoErr(t, err, "unexpected error")
	_ = conn.Close()
	requireErr(t, ImportDatabase(dbFile, true, ImportOptions{}), "expected error")
	requireErr(t, ImportDatabase(filepath.Join(tmp, "missing.db"), true, ImportOptions{}), "expected error")
}

func requireNoErr(t *testing.T, err error, ctx string) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: %v", ctx, err)
	}
}

func requireErr(t *testing.T, err error, ctx string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error: %s", ctx)
	}
}

func requireTrue(t *testing.T, cond bool, ctx string) {
	t.Helper()
	if !cond {
		t.Fatalf("assertion failed: %s", ctx)
	}
}
