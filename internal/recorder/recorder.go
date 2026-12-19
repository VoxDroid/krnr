// Package recorder captures multi-line command sequences from an io.Reader.
package recorder

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"github.com/VoxDroid/krnr/internal/registry"
)

var sentinelTokens = map[string]struct{}{
	":end":  {},
	":save": {},
	":quit": {},
}

func isSentinel(s string) bool {
	_, ok := sentinelTokens[strings.TrimSpace(s)]
	return ok
}

func shouldKeepLine(s string) bool {
	t := strings.TrimSpace(s)
	return t != "" && !strings.HasPrefix(t, "#")
}

func processLineAppend(out *[]string, line string) bool {
	trim := strings.TrimSpace(line)
	if isSentinel(trim) {
		return true
	}
	if shouldKeepLine(trim) {
		*out = append(*out, trim)
	}
	return false
}

func truncateAtStop(s string) (string, bool) {
	if idx := strings.IndexByte(s, 0x1A); idx >= 0 {
		return s[:idx], true
	}
	if idx := strings.Index(s, "^Z"); idx >= 0 {
		return s[:idx], true
	}
	if idx := strings.Index(s, "^z"); idx >= 0 {
		return s[:idx], true
	}
	return s, false
}

// RecordCommands reads lines from r until EOF, a sentinel (:end, :save, :quit),
// or Ctrl+Z / ^Z, returning non-empty, non-comment commands.
func RecordCommands(r io.Reader) ([]string, error) {
	br := bufio.NewReader(r)
	var out []string
	for {
		s, err := br.ReadString('\n')
		if err != nil && err != io.EOF {
			return nil, fmt.Errorf("read commands: %w", err)
		}

		if prefix, stopped := truncateAtStop(s); stopped {
			processLineAppend(&out, prefix)
			return out, nil
		}

		line := strings.TrimRight(s, "\r\n")
		if processLineAppend(&out, line) {
			return out, nil
		}
		if err == io.EOF {
			return out, nil
		}
	}
}

// SaveRecorded creates a command set with the recorded commands.
func SaveRecorded(r *registry.Repository, name string, description *string, commands []string) (int64, error) {
	return r.CreateCommandSet(name, description, nil, nil, commands)
}
