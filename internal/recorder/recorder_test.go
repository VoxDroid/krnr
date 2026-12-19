package recorder

import (
	"errors"
	"strings"
	"testing"

	"github.com/VoxDroid/krnr/internal/config"
	"github.com/VoxDroid/krnr/internal/db"
	"github.com/VoxDroid/krnr/internal/registry"
)

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("boom") }

func TestRecordCommands(t *testing.T) {
	// Comments, blanks, and EOF
	cmds, err := RecordCommands(strings.NewReader("# comment\n\n  echo 1  \necho 2"))
	if err != nil || len(cmds) != 2 || cmds[0] != "echo 1" || cmds[1] != "echo 2" {
		t.Fatalf("got (%v, %v)", cmds, err)
	}

	// Sentinel stops recording
	cmds, err = RecordCommands(strings.NewReader("echo a\n:end\necho b\n"))
	if err != nil || len(cmds) != 1 || cmds[0] != "echo a" {
		t.Fatalf("sentinel got (%v, %v)", cmds, err)
	}

	// Stop markers: 0x1A anywhere, standalone ^Z / ^z line
	for _, input := range []string{"echo 1\x1Aignored", "echo 1\n^Z\necho 2", "echo 1\n ^z \necho 2"} {
		cmds, err = RecordCommands(strings.NewReader(input))
		if err != nil || len(cmds) != 1 || cmds[0] != "echo 1" {
			t.Fatalf("stop marker %q got (%v, %v)", input, cmds, err)
		}
	}

	// Reader error
	if _, err := RecordCommands(errReader{}); err == nil {
		t.Fatal("expected reader error")
	}
}

func TestSaveRecorded(t *testing.T) {
	t.Setenv(config.EnvKRNRHome, t.TempDir())
	conn, err := db.InitDB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	repo := registry.NewRepository(conn)
	desc := "recorded"
	id, err := SaveRecorded(repo, "rec-set", &desc, []string{"echo hi"})
	if err != nil || id <= 0 {
		t.Fatalf("SaveRecorded = (%d, %v)", id, err)
	}
}

func TestRecordCommandsInlineCaretZ(t *testing.T) {
	cmds, err := RecordCommands(strings.NewReader("grep '^z' file.txt\n"))
	if err != nil || len(cmds) != 1 || cmds[0] != "grep '^z' file.txt" {
		t.Fatalf("inline ^z got (%v, %v)", cmds, err)
	}
}
