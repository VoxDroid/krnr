// Package sanitize provides helpers for sanitizing streaming command output
// when presenting it in the TUI. It preserves SGR color codes while stripping
// control sequences that can corrupt terminal state (alternate screen, cursor
// jumps, OSC/DCS/APC/PM/SOS, C1, and raw C0 controls) and caps cursor-forward
// spacing to prevent OOM.
package sanitize

import (
	"regexp"
	"strconv"
	"strings"
)

const maxCursorSpaces = 256

var (
	// Matches both BEL-terminated (\x07) and ST-terminated (\x1b\\) OSC sequences (7-bit and 8-bit).
	oscRe = regexp.MustCompile(`(?:\x1b\]|\x9d)[^\x07\x1b\x9c]*(?:\x07|\x1b\\|\x9c)`)
	// Matches DCS, SOS, PM, and APC control strings (7-bit and 8-bit).
	stringSeqRe = regexp.MustCompile(`(?:\x1b[PX^_]|[\x90\x98\x9e\x9f])[\s\S]*?(?:\x1b\\|\x9c)`)
	// Matches ECMA-48 7-bit and 8-bit CSI sequences.
	csiRe = regexp.MustCompile(`(?:\x1b\[|\x9b)[\x30-\x3f]*[\x20-\x2f]*[\x40-\x7e]`)
	// Strict 7-bit SGR sequence (only digits, ';', ':' parameters).
	sgrOnlyRe = regexp.MustCompile(`^\x1b\[[0-9;:]*m$`)
	// Strips unterminated OSC/DCS/SOS/PM/APC payloads to end of line/string.
	untermStrRe = regexp.MustCompile(`(?:\x1b[\]PX^_]|[\x90\x98\x9d\x9e\x9f])[^\n]*`)
	// Strips any remaining non-SGR ESC sequences (2/3-byte Fe/Fp/Fs/nF, lone ESC).
	escAnyRe = regexp.MustCompile(`\x1b(?:\[[0-9;:]*m|[\x20-\x2f]*[\x30-\x7e])|\x1b`)
	// Strips raw C0/DEL and standalone C1 control bytes other than newline (\n) and tab (\t).
	ctrlRe = regexp.MustCompile(`[\x00-\x08\x0b-\x0c\x0e-\x1a\x1c-\x1f\x7f\x80-\x9f]`)
)

// RunOutput removes non-SGR control sequences (OSC, DCS/APC/PM/SOS, non-SGR CSI,
// unmatched ESC, and raw C0/C1/DEL control bytes) while preserving strict SGR ("m") color sequences.
// Cursor-positioning sequences (CUF "C" and CHA "G") are replaced with bounded
// spaces so side-by-side output remains readable in the TUI.
func RunOutput(in string) string {
	out := strings.ToValidUTF8(in, "")
	out = strings.ReplaceAll(out, "\r\n", "\n")
	out = strings.ReplaceAll(out, "\r", "\n")
	out = stringSeqRe.ReplaceAllString(out, "")
	out = oscRe.ReplaceAllString(out, "")
	out = untermStrRe.ReplaceAllString(out, "")
	out = csiRe.ReplaceAllStringFunc(out, replaceCsi)
	out = escAnyRe.ReplaceAllStringFunc(out, keepStrictSGR)
	return ctrlRe.ReplaceAllString(out, "")
}

func keepStrictSGR(s string) string {
	if sgrOnlyRe.MatchString(s) {
		return s
	}
	return ""
}

func replaceCsi(s string) string {
	switch s[len(s)-1] {
	case 'm':
		return keepStrictSGR(s)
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
	// Both 7-bit "\x1b[" and UTF-8 8-bit "\u009b" occupy 2 bytes.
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
