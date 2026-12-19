package nameutil

import "testing"

func TestValidateAndSanitizeName(t *testing.T) {
	if err := ValidateName("deploy-prod"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := ValidateName("   "); err == nil {
		t.Fatal("expected error for blank name")
	}
	if err := ValidateName(string([]byte{0xff, 0xfe})); err == nil {
		t.Fatal("expected error for invalid UTF-8")
	}
	if err := ValidateName("bad\x00name"); err == nil {
		t.Fatal("expected error for control char")
	}

	if got, changed := SanitizeName(""); got != "" || changed {
		t.Fatalf("expected empty unchanged, got (%q, %v)", got, changed)
	}
	if got, changed := SanitizeName("clean"); got != "clean" || changed {
		t.Fatalf("expected clean unchanged, got (%q, %v)", got, changed)
	}
	if got, changed := SanitizeName(" \u200Bde\x07ploy\uFEFF "); got != "deploy" || !changed {
		t.Fatalf("got (%q, %v), want (deploy, true)", got, changed)
	}
}

func TestBidiAndFormatCharsRejectedAndSanitized(t *testing.T) {
	if err := ValidateName("bad\u202Ename"); err == nil {
		t.Fatalf("expected bidi override U+202E to fail ValidateName")
	}
	clean, changed := SanitizeName("good\u202Ename")
	if !changed || clean != "goodname" {
		t.Fatalf("expected U+202E stripped, got %q (changed=%v)", clean, changed)
	}
}
