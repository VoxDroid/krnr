package user

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/VoxDroid/krnr/internal/config"
)

func TestProfileRoundTripAndClear(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv(config.EnvKRNRHome, tmp)

	// Missing profile returns ok=false, err=nil
	if _, ok, err := GetProfile(); err != nil || ok {
		t.Fatalf("expected missing profile, got ok=%v err=%v", ok, err)
	}
	// Clear when missing is a no-op
	if err := ClearProfile(); err != nil {
		t.Fatalf("ClearProfile on missing failed: %v", err)
	}

	want := Profile{Name: "Alice", Email: "alice@example.com"}
	if err := SetProfile(want); err != nil {
		t.Fatalf("SetProfile failed: %v", err)
	}
	got, ok, err := GetProfile()
	if err != nil || !ok || got != want {
		t.Fatalf("GetProfile = (%+v, %v, %v), want (%+v, true, nil)", got, ok, err, want)
	}

	if err := ClearProfile(); err != nil {
		t.Fatalf("ClearProfile failed: %v", err)
	}
	if _, ok, err := GetProfile(); err != nil || ok {
		t.Fatalf("expected cleared profile, got ok=%v err=%v", ok, err)
	}
}

func TestProfileErrorPaths(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv(config.EnvKRNRHome, tmp)

	// Corrupt JSON
	if err := os.WriteFile(filepath.Join(tmp, "whoami.json"), []byte("{bad"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := GetProfile(); err == nil {
		t.Fatal("expected unmarshal error on corrupt JSON")
	}

	// EnsureDataDir failure propagates across all operations
	origDir := ensureDataDir
	t.Cleanup(func() { ensureDataDir = origDir })
	ensureDataDir = func() (string, error) { return "", errors.New("dir err") }
	if err := SetProfile(Profile{Name: "X"}); err == nil {
		t.Fatal("expected SetProfile dir error")
	}
	if _, _, err := GetProfile(); err == nil {
		t.Fatal("expected GetProfile dir error")
	}
	if err := ClearProfile(); err == nil {
		t.Fatal("expected ClearProfile dir error")
	}
	ensureDataDir = origDir

	origMarshal := marshalIndent
	t.Cleanup(func() { marshalIndent = origMarshal })
	marshalIndent = func(any, string, string) ([]byte, error) { return nil, errors.New("marshal err") }
	if err := SetProfile(Profile{Name: "X"}); err == nil {
		t.Fatal("expected marshal error")
	}
	marshalIndent = origMarshal

	// WriteFile & Rename & ReadFile & Remove errors
	origWrite, origRename, origRead, origRemove := writeFile, renameFile, readFile, removeFile
	t.Cleanup(func() {
		writeFile, renameFile, readFile, removeFile = origWrite, origRename, origRead, origRemove
	})

	writeFile = func(string, []byte, os.FileMode) error { return errors.New("write err") }
	if err := SetProfile(Profile{Name: "X"}); err == nil {
		t.Fatal("expected write error")
	}
	writeFile = origWrite

	renameFile = func(string, string) error { return errors.New("rename err") }
	if err := SetProfile(Profile{Name: "X"}); err == nil {
		t.Fatal("expected rename error")
	}
	renameFile = origRename

	readFile = func(string) ([]byte, error) { return nil, errors.New("perm denied") }
	if _, _, err := GetProfile(); err == nil {
		t.Fatal("expected read error")
	}
	readFile = origRead

	removeFile = func(string) error { return errors.New("remove err") }
	if err := ClearProfile(); err == nil {
		t.Fatal("expected remove error")
	}
}
