package executor

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestSanitizeAndValidateCommand(t *testing.T) {
	if got := Sanitize(" \u200Becho\x07\thello\n "); got != "echo\thello" {
		t.Fatalf("Sanitize got %q", got)
	}
	if err := ValidateCommand("echo ok"); err != nil {
		t.Fatalf("expected valid, got %v", err)
	}
	if err := ValidateCommand(string([]byte{0xff, 0xfe})); err == nil {
		t.Fatal("expected UTF-8 error")
	}
	if err := ValidateCommand("echo \x00 hi"); err == nil {
		t.Fatal("expected NUL error")
	}
	if err := ValidateCommand("   "); err == nil {
		t.Fatal("expected empty error")
	}
	if err := ValidateCommand("rm -rf /"); err == nil {
		t.Fatal("expected blocked security error")
	}
}

func TestShellInvocation(t *testing.T) {
	origOS := currentOS
	t.Cleanup(func() { currentOS = origOS })

	currentOS = "linux"
	sh, args := shellInvocation("echo 1", "")
	if sh != "bash" || len(args) != 2 || args[0] != "-c" {
		t.Fatalf("linux default = (%q, %v)", sh, args)
	}
	currentOS = "windows"
	sh, args = shellInvocation("echo 1", "")
	if sh != "cmd" || args[0] != "/C" {
		t.Fatalf("windows default = (%q, %v)", sh, args)
	}
	sh, args = shellInvocation("echo 1", "cmd.exe")
	if sh != "cmd.exe" || args[0] != "/C" {
		t.Fatalf("cmd override = (%q, %v)", sh, args)
	}
	sh, args = shellInvocation("echo 1", "pwsh")
	if sh != "pwsh" || args[0] != "-NoProfile" {
		t.Fatalf("pwsh override = (%q, %v)", sh, args)
	}
	sh, args = shellInvocation("echo 1", "/bin/sh")
	if sh != "/bin/sh" || args[0] != "-c" {
		t.Fatalf("sh override = (%q, %v)", sh, args)
	}
}

func TestExecute(t *testing.T) {
	// Dry-run
	var out, errBuf bytes.Buffer
	r := New(true, false)
	if err := r.Execute(context.Background(), "echo hello", "", nil, &out, &errBuf); err != nil {
		t.Fatalf("dry-run failed: %v", err)
	}
	if !strings.Contains(out.String(), "[dry-run] echo hello") {
		t.Fatalf("unexpected dry-run output: %q", out.String())
	}

	// Validation error
	if err := r.Execute(context.Background(), "", "", nil, &out, &errBuf); err == nil {
		t.Fatal("expected validation error")
	}

	// Real execution with verbose + cwd + stdin
	out.Reset()
	errBuf.Reset()
	ex := &Executor{DryRun: false, Verbose: true, Shell: "sh"}
	if err := ex.Execute(context.Background(), "cat", t.TempDir(), strings.NewReader("from-stdin\n"), &out, &errBuf); err != nil {
		t.Fatalf("exec failed: %v", err)
	}
	if !strings.Contains(out.String(), "[exec]") || !strings.Contains(out.String(), "from-stdin") {
		t.Fatalf("unexpected exec output: %q", out.String())
	}

	// Nil stdout/stderr defaults to os.Stdout/os.Stderr
	if err := New(true, false).Execute(context.Background(), "echo nil-streams", "", nil, nil, nil); err != nil {
		t.Fatalf("nil streams failed: %v", err)
	}

	// Failing exit code
	if err := ex.Execute(context.Background(), "exit 7", "", nil, &out, &errBuf); err == nil {
		t.Fatal("expected non-zero exit error")
	}

	// Force still rejects structurally invalid commands (empty/NUL/bad UTF-8)
	forced := &Executor{DryRun: true, Force: true}
	if err := forced.Execute(context.Background(), "   ", "", nil, &out, &errBuf); err == nil {
		t.Fatal("expected structural error even with Force=true")
	}
	if err := ValidateCommand("r\u200Bm -rf /"); err == nil {
		t.Fatal("expected zero-width obfuscated destructive command to be blocked")
	}
	if err := New(true, false).Execute(context.Background(), "rm -rf /", "", nil, &out, &errBuf); err == nil {
		t.Fatal("expected Execute to block destructive command when Force=false")
	}
}
