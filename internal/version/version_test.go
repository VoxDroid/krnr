package version

import (
	"strings"
	"testing"
)

func TestInfo(t *testing.T) {
	got := Info()
	if !strings.Contains(got, Version) || !strings.Contains(got, Commit) || !strings.Contains(got, BuildDate) {
		t.Fatalf("unexpected Info() output: %q", got)
	}
}
