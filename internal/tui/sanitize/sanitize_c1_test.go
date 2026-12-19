package sanitize

import "testing"

func TestRunOutputC1AndControlSequences(t *testing.T) {
	// 8-bit C1 CSI SGR (U+009B) is stripped (only 7-bit ESC[...m preserved)
	if got := RunOutput("a\u009b31mb"); got != "ab" {
		t.Fatalf("8-bit C1 SGR got %q", got)
	}
	// 8-bit C1 CUF (U+009B) converts to bounded spaces
	if got := RunOutput("a\u009b3Cb"); got != "a   b" {
		t.Fatalf("8-bit C1 CUF got %q", got)
	}
	// APC/PM/SOS and raw C0/DEL controls stripped, tab/newline preserved
	in := "ok\x1b_apc\x1b\\\x1b^pm\x1b\\\x1bXsos\x1b\\\x00\x07\x7f\t\nend"
	if got := RunOutput(in); got != "ok\t\nend" {
		t.Fatalf("control strip got %q", got)
	}
}
