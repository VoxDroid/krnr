package importer

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestValidateSQLiteHeaderAndErrorPaths(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("KRNR_HOME", tmp)

	// Non-SQLite file >= 100 bytes rejected before sqlOpen
	bad := filepath.Join(tmp, "not_sqlite.db")
	if err := os.WriteFile(bad, make([]byte, 200), 0o600); err != nil {
		t.Fatalf("write bad: %v", err)
	}
	if err := ImportDatabase(bad, true, ImportOptions{}); err == nil {
		t.Fatalf("expected non-sqlite header error on ImportDatabase")
	}
	if err := ImportCommandSet(bad, ImportOptions{}); err == nil {
		t.Fatalf("expected non-sqlite header error on ImportCommandSet")
	}

	// openFile error inside validateSQLiteFile
	origOpen := openFile
	openFile = func(string) (*os.File, error) { return nil, errors.New("open boom") }
	_, err := validateSQLiteFile(bad)
	openFile = origOpen
	if err == nil {
		t.Fatalf("expected openFile error")
	}

	// openFile error inside copySQLiteAtomic
	openFile = func(string) (*os.File, error) { return nil, errors.New("copy open boom") }
	err = copySQLiteAtomic(bad, filepath.Join(tmp, "dst.db"))
	openFile = origOpen
	if err == nil {
		t.Fatalf("expected copySQLiteAtomic open error")
	}

	// os.Rename failure inside copySQLiteAtomic (dst is a non-empty directory)
	dstDir := filepath.Join(tmp, "dst_as_dir")
	if err := os.MkdirAll(filepath.Join(dstDir, "nested"), 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := copySQLiteAtomic(bad, dstDir); err == nil {
		t.Fatalf("expected rename failure when dst is non-empty dir")
	}
}
