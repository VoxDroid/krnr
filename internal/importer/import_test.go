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
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	repo := registry.NewRepository(conn)
	desc := "desc"
	aname := "Bob"
	aemail := "bob@example.com"
	id, err := repo.CreateCommandSet(name, &desc, &aname, &aemail, cmds)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = conn.Exec("UPDATE command_sets SET last_run = '2026-01-01T00:00:00Z' WHERE id = ?", id)
	if tag != "" {
		if err := repo.AddTagToCommandSet(id, tag); err != nil {
			t.Fatal(err)
		}
	}
	dst := filepath.Join(dir, name+".db")
	if err := exporter.ExportCommandSet(conn, name, dst); err != nil {
		t.Fatal(err)
	}
	return dst
}

func TestImportPoliciesAndDatabase(t *testing.T) {
	tmp := t.TempDir()
	expFile := makeExportedFile(t, tmp, "deploy", []string{"echo 1", "echo 2"}, "prod")

	// Point active DB to fresh home
	dstHome := filepath.Join(tmp, "dst")
	t.Setenv(config.EnvKRNRHome, dstHome)

	// ImportDatabase into non-existent destination succeeds
	if err := ImportDatabase(expFile, false, ImportOptions{}); err != nil {
		t.Fatalf("ImportDatabase fresh failed: %v", err)
	}
	// Existing DB without overwrite or OnConflict fails
	if err := ImportDatabase(expFile, false, ImportOptions{}); err == nil {
		t.Fatal("expected error when DB exists and overwrite=false without OnConflict")
	}
	// Existing DB without overwrite but with OnConflict delegates to ImportCommandSet (skip)
	if err := ImportDatabase(expFile, false, ImportOptions{OnConflict: "skip"}); err != nil {
		t.Fatalf("ImportDatabase delegate skip failed: %v", err)
	}
	// Overwrite replaces DB
	if err := ImportDatabase(expFile, true, ImportOptions{}); err != nil {
		t.Fatalf("ImportDatabase overwrite failed: %v", err)
	}

	// Rename (default policy) creates deploy-import-1 and deploy-import-2
	if err := ImportCommandSet(expFile, ImportOptions{}); err != nil {
		t.Fatalf("rename 1 failed: %v", err)
	}
	if err := ImportCommandSet(expFile, ImportOptions{OnConflict: "rename"}); err != nil {
		t.Fatalf("rename 2 failed: %v", err)
	}

	// Overwrite single set
	expFile2 := makeExportedFile(t, filepath.Join(tmp, "v2"), "deploy", []string{"echo 2", "echo 3"}, "release")
	t.Setenv(config.EnvKRNRHome, dstHome)
	if err := ImportCommandSet(expFile2, ImportOptions{OnConflict: "overwrite"}); err != nil {
		t.Fatalf("overwrite set failed: %v", err)
	}

	// Merge with dedupe=true and dedupe=false
	if err := ImportCommandSet(expFile, ImportOptions{OnConflict: "merge", Dedupe: true}); err != nil {
		t.Fatalf("merge dedupe failed: %v", err)
	}
	if err := ImportCommandSet(expFile, ImportOptions{OnConflict: "merge", Dedupe: false}); err != nil {
		t.Fatalf("merge no-dedupe failed: %v", err)
	}

	// Verify legacy DB without author columns imports cleanly
	legacyPath := filepath.Join(tmp, "legacy.db")
	lc, _ := sql.Open("sqlite", legacyPath)
	_, _ = lc.Exec(`CREATE TABLE command_sets (id INTEGER PRIMARY KEY, name TEXT, description TEXT, created_at TEXT, last_run TEXT);
		CREATE TABLE commands (id INTEGER PRIMARY KEY, command_set_id INTEGER, position INTEGER, command TEXT);
		INSERT INTO command_sets (id, name, description, created_at) VALUES (1, 'legacy-set', 'old', '2025-01-01');
		INSERT INTO commands (command_set_id, position, command) VALUES (1, 1, 'echo legacy');`)
	_ = lc.Close()
	if err := ImportCommandSet(legacyPath, ImportOptions{OnConflict: "rename"}); err != nil {
		t.Fatalf("legacy import failed: %v", err)
	}
}

func TestImportErrorPaths(t *testing.T) {
	tmp := t.TempDir()
	expFile := makeExportedFile(t, tmp, "s1", []string{"echo 1"}, "")
	dstHome := filepath.Join(tmp, "dst")
	t.Setenv(config.EnvKRNRHome, dstHome)

	if err := ImportCommandSet(expFile, ImportOptions{OnConflict: "invalid"}); err == nil {
		t.Fatal("expected unknown policy error")
	}

	// Invalid source DB (no command_sets table)
	badDB := filepath.Join(tmp, "bad.db")
	bc, _ := sql.Open("sqlite", badDB)
	_, _ = bc.Exec("CREATE TABLE other (id INT)")
	_ = bc.Close()
	if err := ImportDatabase(badDB, true, ImportOptions{}); err == nil {
		t.Fatal("expected invalid source DB error")
	}
	if err := ImportCommandSet(badDB, ImportOptions{}); err == nil {
		t.Fatal("expected query source command_sets error")
	}

	// Missing commands table in source
	noCmdDB := filepath.Join(tmp, "nocmd.db")
	nc, _ := sql.Open("sqlite", noCmdDB)
	_, _ = nc.Exec(`CREATE TABLE command_sets (id INTEGER PRIMARY KEY, name TEXT, description TEXT, created_at TEXT, last_run TEXT);
		INSERT INTO command_sets (id, name, created_at) VALUES (1, 'x', '2026-01-01');`)
	_ = nc.Close()
	if err := ImportCommandSet(noCmdDB, ImportOptions{}); err == nil {
		t.Fatal("expected query source commands error")
	}

	// Injectable I/O error branches
	origPath, origInit, origOpen, origCreate, origMkdir, origCopy, origSQL := dbPathFunc, initDBFunc, openFile, createFile, mkdirAll, ioCopy, sqlOpen
	t.Cleanup(func() {
		dbPathFunc, initDBFunc, openFile, createFile, mkdirAll, ioCopy, sqlOpen = origPath, origInit, origOpen, origCreate, origMkdir, origCopy, origSQL
	})

	dbPathFunc = func() (string, error) { return "", errors.New("path err") }
	if err := ImportDatabase(expFile, true, ImportOptions{}); err == nil {
		t.Fatal("expected dbPath error")
	}
	dbPathFunc = origPath

	sqlOpen = func(string, string) (*sql.DB, error) { return nil, errors.New("sql err") }
	if err := ImportDatabase(expFile, true, ImportOptions{}); err == nil {
		t.Fatal("expected sqlOpen error in ImportDatabase")
	}
	if err := ImportCommandSet(expFile, ImportOptions{}); err == nil {
		t.Fatal("expected sqlOpen error in ImportCommandSet")
	}
	sqlOpen = origSQL

	openFile = func(string) (*os.File, error) { return nil, errors.New("open err") }
	if err := ImportDatabase(expFile, true, ImportOptions{}); err == nil {
		t.Fatal("expected openFile error")
	}
	openFile = origOpen

	mkdirAll = func(string, os.FileMode) error { return errors.New("mkdir err") }
	if err := ImportDatabase(expFile, true, ImportOptions{}); err == nil {
		t.Fatal("expected mkdir error")
	}
	mkdirAll = origMkdir

	createFile = func(string) (*os.File, error) { return nil, errors.New("create err") }
	if err := ImportDatabase(expFile, true, ImportOptions{}); err == nil {
		t.Fatal("expected create error")
	}
	createFile = origCreate

	ioCopy = func(io.Writer, io.Reader) (int64, error) { return 0, errors.New("copy err") }
	if err := ImportDatabase(expFile, true, ImportOptions{}); err == nil {
		t.Fatal("expected copy error")
	}
	ioCopy = origCopy

	initDBFunc = func() (*sql.DB, error) { return nil, errors.New("init err") }
	if err := ImportCommandSet(expFile, ImportOptions{}); err == nil {
		t.Fatal("expected initDB error")
	}
	initDBFunc = origInit

	// Destination closed DB triggers applyImportItem error paths (insert, overwrite delete, merge replace)
	closedDst, _ := sql.Open("sqlite", ":memory:")
	_ = closedDst.Close()
	repo := registry.NewRepository(closedDst)
	if err := insertSet(closedDst, repo, "a", srcRow{}); err == nil {
		t.Fatal("expected insertSet error on closed dst")
	}
	if err := applyImportItem(closedDst, repo, srcRow{name: "a"}, "rename", false); err == nil {
		t.Fatal("expected applyImportItem error on closed dst")
	}

	// Trigger overwrite & merge error paths using a real DB whose commands table is dropped
	liveConn, _ := dbpkg.InitDB()
	t.Cleanup(func() { _ = liveConn.Close() })
	liveRepo := registry.NewRepository(liveConn)
	_, _ = liveRepo.CreateCommandSet("target", nil, nil, nil, []string{"echo 1"})
	_, _ = liveConn.Exec("DROP TABLE commands")
	if err := applyImportItem(liveConn, liveRepo, srcRow{name: "target", commands: []string{"echo 2"}}, "merge", false); err == nil {
		t.Fatal("expected merge ReplaceCommands error")
	}
	if err := applyImportItem(liveConn, liveRepo, srcRow{name: "target", commands: []string{"echo 2"}}, "overwrite", false); err == nil {
		t.Fatal("expected overwrite DeleteCommandSet error")
	}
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
	if err := ImportCommandSet(badNameDB, ImportOptions{OnConflict: "rename"}); err == nil {
		t.Fatal("expected applyImportItem error for blank name")
	}

	// Trigger overwrite DeleteCommandSet error when existing exists using a BEFORE DELETE trigger
	liveConn, _ := dbpkg.InitDB()
	t.Cleanup(func() { _ = liveConn.Close() })
	liveRepo := registry.NewRepository(liveConn)
	_, _ = liveRepo.CreateCommandSet("ovr", nil, nil, nil, []string{"echo 1"})
	_, _ = liveConn.Exec("CREATE TRIGGER block_del BEFORE DELETE ON command_sets BEGIN SELECT RAISE(ABORT, 'blocked'); END;")
	if err := applyImportItem(liveConn, liveRepo, srcRow{name: "ovr", commands: []string{"echo 2"}}, "overwrite", false); err == nil {
		t.Fatal("expected overwrite delete error")
	}
	_, _ = liveConn.Exec("CREATE TRIGGER block_cmd_del BEFORE DELETE ON commands BEGIN SELECT RAISE(ABORT, 'blocked'); END;")
	if err := applyImportItem(liveConn, liveRepo, srcRow{name: "ovr", commands: []string{"echo 2"}}, "merge", false); err == nil {
		t.Fatal("expected merge ReplaceCommands error")
	}
}

func TestImportDatabaseSameFileAndInvalidSource(t *testing.T) {
	tmp := t.TempDir()
	dbFile := filepath.Join(tmp, "krnr.db")
	t.Setenv(config.EnvKRNRDB, dbFile)
	conn, err := dbpkg.InitDB()
	if err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()
	if err := ImportDatabase(dbFile, true, ImportOptions{}); err == nil {
		t.Fatal("expected SameFile error when importing DB onto itself")
	}
	if err := ImportDatabase(filepath.Join(tmp, "missing.db"), true, ImportOptions{}); err == nil {
		t.Fatal("expected error for missing source db")
	}
}
