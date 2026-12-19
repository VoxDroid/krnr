package release

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateChecksums(t *testing.T) {
	dir := t.TempDir()
	f1 := filepath.Join(dir, "b.bin")
	f2 := filepath.Join(dir, "a.bin")
	if err := os.WriteFile(f1, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f2, []byte("world"), 0o600); err != nil {
		t.Fatal(err)
	}

	out, err := GenerateChecksums([]string{f1, f2})
	if err != nil {
		t.Fatalf("GenerateChecksums failed: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 2 || !strings.HasSuffix(lines[0], "  a.bin") || !strings.HasSuffix(lines[1], "  b.bin") {
		t.Fatalf("unexpected checksums:\n%s", out)
	}

	// Error paths: missing file and directory read error
	if _, err := GenerateChecksums([]string{filepath.Join(dir, "missing.bin")}); err == nil {
		t.Fatal("expected error for missing file")
	}
	if _, err := ChecksumFile(dir); err == nil {
		t.Fatal("expected error when hashing a directory")
	}
}
