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

func TestRunOutputStrictSGRAndUnmatchedESC(t *testing.T) {
	// Non-SGR CSI ending in 'm' (xterm modifyOtherKeys) must be stripped
	if got := RunOutput("\x1b[>4;2mhello"); got != "hello" {
		t.Fatalf("expected modifyOtherKeys stripped, got %q", got)
	}
	// 2-byte/3-byte ESC sequences (RIS, charset switch) and lone ESC must be stripped
	if got := RunOutput("\x1bc\x1b(0ok\x1b"); got != "ok" {
		t.Fatalf("expected unmatched ESC stripped, got %q", got)
	}
	// Standalone C1 controls (NEL U+0085) must be stripped while valid SGR stays
	if got := RunOutput("\x1b[32mgreen\x1b[0m\u0085"); got != "\x1b[32mgreen\x1b[0m" {
		t.Fatalf("expected SGR preserved and C1 stripped, got %q", got)
	}
}

func TestAdversarialRawC1AndUnterminatedOSC(t *testing.T) {
	// Raw single-byte 0x9d (invalid UTF-8) and unterminated OSC payload must not survive
	got := RunOutput("ok\x9dtitle\x1b]0;pwned-payload\nafter")
	if strings.Contains(got, "pwned") || strings.Contains(got, "\x9d") {
		t.Fatalf("expected raw C1 and unterminated OSC payload stripped, got %q", got)
	}
	if !strings.Contains(got, "after") {
		t.Fatalf("expected text after newline preserved, got %q", got)
	}
}
