// Package executor executes shell commands safely with streaming I/O,
// sanitization, dry-run mode, and cross-platform shell selection.
package executor

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/VoxDroid/krnr/internal/security"
)

// Runner is the interface used by CLI and TUI components to execute commands.
type Runner interface {
	Execute(ctx context.Context, command string, cwd string, stdin io.Reader, stdout io.Writer, stderr io.Writer) error
}

// Executor executes commands via the platform default shell or an explicit override.
type Executor struct {
	DryRun  bool
	Verbose bool
	Shell   string
	Force   bool
}

var (
	currentOS   = runtime.GOOS
	execCommand = exec.CommandContext
)

// New constructs a Runner backed by Executor.
func New(dry, verbose bool) Runner {
	return &Executor{DryRun: dry, Verbose: verbose}
}

// Sanitize strips non-printable control characters (preserving tabs and newlines)
// and zero-width invisible characters introduced by copy/paste, then trims whitespace.
func Sanitize(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch r {
		case '\u200B', '\u200C', '\u200D', '\uFEFF':
			continue
		case '\t', '\n', '\r':
			b.WriteRune(r)
			continue
		}
		if unicode.IsControl(r) {
			continue
		}
		b.WriteRune(r)
	}
	return strings.TrimSpace(b.String())
}

func validateStructure(s string) (string, error) {
	if !utf8.ValidString(s) {
		return "", fmt.Errorf("invalid command: invalid UTF-8 encoding")
	}
	if strings.ContainsRune(s, '\x00') {
		return "", fmt.Errorf("invalid command: contains NUL byte")
	}
	clean := Sanitize(s)
	if clean == "" {
		return "", fmt.Errorf("invalid command: empty command")
	}
	return clean, nil
}

// ValidateCommand checks that s is valid UTF-8, non-empty after sanitization,
// free of NUL bytes, and passes conservative security policy checks.
func ValidateCommand(s string) error {
	clean, err := validateStructure(s)
	if err != nil {
		return err
	}
	if err := security.CheckAllowed(clean); err != nil {
		return fmt.Errorf("blocked command: %w", err)
	}
	return nil
}

// shellInvocation resolves the shell executable and flags for command.
func shellInvocation(command string, overrideShell string) (string, []string) {
	sh := strings.TrimSpace(overrideShell)
	if sh == "" {
		if currentOS == "windows" {
			return "cmd", []string{"/C", command}
		}
		return "bash", []string{"-c", command}
	}
	base := strings.ToLower(filepath.Base(sh))
	base = strings.TrimSuffix(base, ".exe")
	switch base {
	case "cmd":
		return sh, []string{"/C", command}
	case "powershell", "pwsh":
		return sh, []string{"-NoProfile", "-NonInteractive", "-Command", command}
	default:
		return sh, []string{"-c", command}
	}
}

// Execute validates, sanitizes, and runs command with streaming stdin/stdout/stderr.
func (e *Executor) Execute(ctx context.Context, command string, cwd string, stdin io.Reader, stdout io.Writer, stderr io.Writer) error {
	clean, err := validateStructure(command)
	if err != nil {
		return err
	}
	if !e.Force {
		if err := security.CheckAllowed(clean); err != nil {
			return fmt.Errorf("blocked command: %w", err)
		}
	}
	if stdout == nil {
		stdout = os.Stdout
	}
	if stderr == nil {
		stderr = os.Stderr
	}
	if e.DryRun {
		_, _ = fmt.Fprintf(stdout, "[dry-run] %s\n", clean)
		return nil
	}
	shell, args := shellInvocation(clean, e.Shell)
	if e.Verbose {
		_, _ = fmt.Fprintf(stdout, "[exec] %s %s\n", shell, strings.Join(args, " "))
	}
	cmd := execCommand(ctx, shell, args...)
	if cwd != "" {
		cmd.Dir = cwd
	}
	cmd.Stdin = stdin
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("execute %q: %w", clean, err)
	}
	return nil
}
