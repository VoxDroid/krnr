package sanitize

import (
	"strings"
	"testing"
)

func TestRunOutput(t *testing.T) {
	// Preserves SGR colors and normalizes CRLF/CR
	got := RunOutput("\x1b[32mOK\x1b[0m\r\nline2\rline3")
	want := "\x1b[32mOK\x1b[0m\nline2\nline3"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}

	// Strips BEL and ST OSC sequences and alt-screen/clear-screen CSI
	got = RunOutput("\x1b]0;title\x07\x1b]52;c;abc\x1b\\\x1b[?1049h\x1b[2Jhello")
	if got != "hello" {
		t.Fatalf("got %q, want %q", got, "hello")
	}

	// Converts CUF (C) and CHA (G) to spaces, handles default/semicolon/invalid/huge params
	if got := RunOutput("a\x1b[Cb"); got != "a b" {
		t.Fatalf("default CUF got %q", got)
	}
	if got := RunOutput("a\x1b[3;1Cb"); got != "a   b" {
		t.Fatalf("semicolon CUF got %q", got)
	}
	if got := RunOutput("a\x1b[0Cb"); got != "a b" {
		t.Fatalf("zero CUF got %q", got)
	}
	if got := RunOutput("a\x1b[99999Cb"); got != "a"+strings.Repeat(" ", maxCursorSpaces)+"b" {
		t.Fatalf("capped CUF length = %d", len(got))
	}
	if got := RunOutput("a\x1b[10Gb"); got != "a  b" {
		t.Fatalf("CHA got %q", got)
	}
}
