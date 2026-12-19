package interactive

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestConfirmAndPrompt(t *testing.T) {
	if !ConfirmReader("Proceed?", strings.NewReader("y\n")) {
		t.Fatal("expected y to confirm")
	}
	if !ConfirmReader("Proceed?", strings.NewReader("YES\n")) {
		t.Fatal("expected YES to confirm")
	}
	if ConfirmReader("Proceed?", strings.NewReader("n\n")) {
		t.Fatal("expected n to reject")
	}
	if got := PromptReader("Enter", strings.NewReader("  hello world \n")); got != "hello world" {
		t.Fatalf("got %q", got)
	}

	// Cover Confirm and Prompt wrappers using a temp stdin pipe
	origStdin := os.Stdin
	t.Cleanup(func() { os.Stdin = origStdin })

	r1, w1, _ := os.Pipe()
	os.Stdin = r1
	_, _ = w1.WriteString("y\n")
	_ = w1.Close()
	if !Confirm("Continue?") {
		t.Fatal("expected Confirm to return true")
	}
	_ = r1.Close()

	r2, w2, _ := os.Pipe()
	os.Stdin = r2
	_, _ = w2.WriteString("val\n")
	_ = w2.Close()
	if got := Prompt("Val"); got != "val" {
		t.Fatalf("expected Prompt to return val, got %q", got)
	}
	_ = r2.Close()
}

func TestOpenEditor(t *testing.T) {
	origOS, origExec := currentOS, execCommand
	t.Cleanup(func() { currentOS, execCommand = origOS, origExec })

	var capturedName string
	var capturedArgs []string
	execCommand = func(name string, arg ...string) *exec.Cmd {
		capturedName = name
		capturedArgs = arg
		return exec.Command("true")
	}

	// Multi-token EDITOR
	t.Setenv("EDITOR", "code --wait")
	if err := OpenEditor("/tmp/file.txt"); err != nil {
		t.Fatalf("OpenEditor failed: %v", err)
	}
	if capturedName != "code" || len(capturedArgs) != 2 || capturedArgs[0] != "--wait" || capturedArgs[1] != "/tmp/file.txt" {
		t.Fatalf("unexpected invocation: %q %v", capturedName, capturedArgs)
	}

	// Unclosed quote falls back to raw string
	t.Setenv("EDITOR", `"unterminated`)
	if err := OpenEditor("/tmp/file.txt"); err != nil {
		t.Fatalf("OpenEditor fallback failed: %v", err)
	}

	// Default Unix & Windows fallbacks
	t.Setenv("EDITOR", "")
	currentOS = "linux"
	if err := OpenEditor("/tmp/a"); err != nil {
		t.Fatalf("OpenEditor: %v", err)
	}
	if capturedName != "vi" {
		t.Fatalf("expected vi on linux, got %q", capturedName)
	}
	currentOS = "windows"
	if err := OpenEditor("/tmp/a"); err != nil {
		t.Fatalf("OpenEditor: %v", err)
	}
	if capturedName != "notepad" {
		t.Fatalf("expected notepad on windows, got %q", capturedName)
	}

	// Command failure
	execCommand = func(string, ...string) *exec.Cmd { return exec.Command("false") }
	if err := OpenEditor("/tmp/a"); err == nil {
		t.Fatal("expected error when editor fails")
	}
}
