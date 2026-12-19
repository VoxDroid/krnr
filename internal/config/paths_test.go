package config

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestDataDirAndDBPathEnvPrecedence(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv(EnvKRNRHome, tmp)
	t.Setenv(EnvKRNRDB, "")

	d, err := DataDir()
	if err != nil || d != tmp {
		t.Fatalf("DataDir() = (%q, %v), want (%q, nil)", d, err, tmp)
	}
	dbp, err := DBPath()
	wantDB := filepath.Join(tmp, "krnr.db")
	if err != nil || dbp != wantDB {
		t.Fatalf("DBPath() = (%q, %v), want (%q, nil)", dbp, err, wantDB)
	}

	customDB := filepath.Join(tmp, "custom.db")
	t.Setenv(EnvKRNRDB, customDB)
	dbp, err = DBPath()
	if err != nil || dbp != customDB {
		t.Fatalf("DBPath() with KRNR_DB = (%q, %v), want (%q, nil)", dbp, err, customDB)
	}
}

func TestDataDirDefaultAndErrors(t *testing.T) {
	t.Setenv(EnvKRNRHome, "")
	t.Setenv(EnvKRNRDB, "")

	origHome := userHomeDir
	t.Cleanup(func() { userHomeDir = origHome })

	tmp := t.TempDir()
	userHomeDir = func() (string, error) { return tmp, nil }
	d, err := DataDir()
	if err != nil || d != filepath.Join(tmp, ".krnr") {
		t.Fatalf("DataDir() = (%q, %v)", d, err)
	}

	userHomeDir = func() (string, error) { return "", nil }
	if _, err := DataDir(); err == nil {
		t.Fatal("expected error when home is empty")
	}

	userHomeDir = func() (string, error) { return "", errors.New("no home") }
	if _, err := DataDir(); err == nil {
		t.Fatal("expected error from userHomeDir")
	}
	if _, err := DBPath(); err == nil {
		t.Fatal("expected DBPath error when DataDir fails")
	}
	if _, err := EnsureDataDir(); err == nil {
		t.Fatal("expected EnsureDataDir error when DataDir fails")
	}
}

func TestEnsureDataDirSuccessAndError(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "sub")
	t.Setenv(EnvKRNRHome, tmp)

	d, err := EnsureDataDir()
	if err != nil || d != tmp {
		t.Fatalf("EnsureDataDir() = (%q, %v)", d, err)
	}
	if _, err := os.Stat(tmp); err != nil {
		t.Fatalf("expected dir to exist: %v", err)
	}

	origMkdir := mkdirAll
	t.Cleanup(func() { mkdirAll = origMkdir })
	mkdirAll = func(string, os.FileMode) error { return errors.New("mkdir failed") }
	if _, err := EnsureDataDir(); err == nil {
		t.Fatal("expected error when mkdirAll fails")
	}
}

func TestDefaultShellHint(t *testing.T) {
	origOS := currentOS
	t.Cleanup(func() { currentOS = origOS })

	currentOS = "linux"
	if got := DefaultShellHint(); got != "bash -c <cmd>" {
		t.Fatalf("unexpected linux hint: %q", got)
	}
	currentOS = "windows"
	if got := DefaultShellHint(); got != "cmd /C <cmd> or pwsh -Command <cmd>" {
		t.Fatalf("unexpected windows hint: %q", got)
	}
}
