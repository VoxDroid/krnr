package interactive

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/kballard/go-shellquote"
)

var (
	currentOS   = runtime.GOOS
	execCommand = exec.Command
)

// OpenEditor opens the given file in the user's preferred editor.
// It respects $EDITOR (supporting arguments like "code --wait").
// Defaults to notepad on Windows and vi on Unix.
func OpenEditor(path string) error {
	editor := strings.TrimSpace(os.Getenv("EDITOR"))
	if editor == "" {
		if currentOS == "windows" {
			editor = "notepad"
		} else {
			editor = "vi"
		}
	}
	parts, err := shellquote.Split(editor)
	if err != nil || len(parts) == 0 {
		parts = []string{editor}
	}
	args := append(parts[1:], path)
	cmd := execCommand(parts[0], args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("open editor: %w", err)
	}
	return nil
}
