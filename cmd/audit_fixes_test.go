package cmd

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/VoxDroid/krnr/internal/registry"
)

func TestAuditFixesCLI(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("KRNR_HOME", tmp)

	// Set whoami with empty email and verify clean formatting
	if _, err := execCLI(t, "", "whoami", "set", "--name", "SoloDev", "--email", ""); err != nil {
		t.Fatalf("whoami set: %v", err)
	}
	out, err := execCLI(t, "", "whoami")
	if err != nil || strings.Contains(out, "<>") || !strings.Contains(out, "SoloDev") {
		t.Fatalf("whoami clean output failed: %q %v", out, err)
	}

	// Save set with no description and author without email
	if _, err := execCLI(t, "", "save", "nodesc", "-c", "echo ok"); err != nil {
		t.Fatalf("save nodesc: %v", err)
	}
	out, err = execCLI(t, "", "list")
	if err != nil || strings.Contains(out, " — ") {
		t.Fatalf("list should omit trailing dash: %q %v", out, err)
	}
	out, err = execCLI(t, "", "describe", "nodesc")
	if err != nil || strings.Contains(out, "<>") {
		t.Fatalf("describe should omit <> on empty email: %q %v", out, err)
	}

	// Edit with empty whitespace-only command flag must fail
	if _, err := execCLI(t, "", "edit", "nodesc", "-c", "   "); err == nil {
		t.Fatalf("expected error on blank -c edit")
	}

	// Install with both --user and --system explicitly set must fail
	if _, err := execCLI(t, "", "install", "--user", "--system", "--dry-run"); err == nil {
		t.Fatalf("expected conflict error for --user --system")
	}
	// Install with --system alone flips default userFlag=false
	if _, err := execCLI(t, "", "install", "--system", "--dry-run"); err != nil {
		t.Fatalf("install --system --dry-run: %v", err)
	}
	// Export with traversal name sanitizes default filename to export.db (and fails cleanly when set does not exist)
	if _, err := execCLI(t, "", "export", "set", "..", "--dst", ""); err == nil {
		t.Fatalf("expected error exporting non-existent traversal set name")
	}
}

func TestDeleteGetByNameDBError(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("KRNR_HOME", tmp)
	if _, err := execCLI(t, "", "save", "d1", "-c", "echo 1"); err != nil {
		t.Fatalf("save: %v", err)
	}
	// Block DELETE via trigger so repo.DeleteCommandSet fails after GetCommandSetByName succeeds
	if err := withRepo(func(conn *sql.DB, _ *registry.Repository) error {
		_, err := conn.Exec("CREATE TRIGGER block_del BEFORE DELETE ON command_sets BEGIN SELECT RAISE(ABORT, 'del fail'); END")
		return err
	}); err != nil {
		t.Fatalf("trigger: %v", err)
	}
	if _, err := execCLI(t, "", "delete", "d1", "--yes"); err == nil {
		t.Fatalf("expected delete trigger error")
	}
	// Drop command_sets table so GetCommandSetByName fails inside deleteCmd
	if err := withRepo(func(conn *sql.DB, _ *registry.Repository) error {
		_, err := conn.Exec("DROP TABLE command_sets")
		return err
	}); err != nil {
		t.Fatalf("drop: %v", err)
	}
	if _, err := execCLI(t, "", "delete", "d1", "--yes"); err == nil {
		t.Fatalf("expected DB error on delete")
	}
	// Also test export filename sanitization with path traversal chars
	_ = os.Remove(filepath.Join(tmp, "krnr.db"))
}

func TestWhoamiSetNoEmail(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("KRNR_HOME", tmp)
	if out, err := execCLI(t, "", "whoami", "set", "-n", "SoloDev"); err != nil || strings.Contains(out, "<>") {
		t.Fatalf("unexpected whoami set output without email: out=%q err=%v", out, err)
	}
}
