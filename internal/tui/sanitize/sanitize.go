// Package sanitize provides helpers for sanitizing streaming command output
// when presenting it in the TUI. It preserves SGR color codes while stripping
// control sequences that can corrupt terminal state (alternate screen, cursor
// jumps, OSC sequences) and caps cursor-forward spacing to prevent OOM.
package sanitize

import (
	"regexp"
	"strconv"
	"strings"
)

const maxCursorSpaces = 256

var (
	// Matches both BEL-terminated (\x07) and ST-terminated (\x1b\\) OSC sequences.
	oscRe = regexp.MustCompile(`\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)`)
	// Matches Device Control Strings (DCS: ESC P ... ESC \).
	dcsRe = regexp.MustCompile(`\x1bP[\s\S]*?\x1b\\`)
	csiRe = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]`)
)

// RunOutput removes non-SGR control sequences (OSC, DCS, and non-SGR CSI) while
// preserving SGR ("m") color sequences. Cursor-positioning sequences (CUF "C"
// and CHA "G") are replaced with bounded spaces so side-by-side output remains
// readable in the TUI.
func RunOutput(in string) string {
	out := strings.ReplaceAll(in, "\r\n", "\n")
	out = strings.ReplaceAll(out, "\r", "\n")
	out = dcsRe.ReplaceAllString(out, "")
	out = oscRe.ReplaceAllString(out, "")
	return csiRe.ReplaceAllStringFunc(out, replaceCsi)
}

func replaceCsi(s string) string {
	switch s[len(s)-1] {
	case 'm':
		return s
	case 'C':
		n := csiParam(s, 1)
		if n > maxCursorSpaces {
			n = maxCursorSpaces
		}
		return strings.Repeat(" ", n)
	case 'G':
		return "  "
	default:
		return ""
	}
}

func csiParam(s string, def int) int {
	body := strings.TrimLeft(s[2:len(s)-1], "?")
	if body == "" {
		return def
	}
	if idx := strings.IndexByte(body, ';'); idx >= 0 {
		body = body[:idx]
	}
	if n, err := strconv.Atoi(body); err == nil && n > 0 {
		return n
	}
	return def
}
