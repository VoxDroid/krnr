package adapters

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/VoxDroid/krnr/internal/db"
	"github.com/VoxDroid/krnr/internal/install"
	"github.com/VoxDroid/krnr/internal/registry"
)

func TestRegistryAdapterFull(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("KRNR_HOME", tmp)
	conn, err := db.InitDB()
	if err != nil {
		t.Fatal(err)
	}
	repo := registry.NewRepository(conn)
	ad := NewRegistryAdapter(repo)
	ctx := context.Background()

	// Save with all fields
	cs := CommandSetSummary{
		Name:        "alpha",
		Description: "desc",
		AuthorName:  "Alice",
		AuthorEmail: "alice@example.com",
		Commands:    []string{"echo 1", "echo 2"},
	}
	if err := ad.SaveCommandSet(ctx, cs); err != nil {
		t.Fatalf("SaveCommandSet: %v", err)
	}
	// List
	list, err := ad.ListCommandSets(ctx)
	if err != nil || len(list) != 1 {
		t.Fatalf("ListCommandSets: %v %v", list, err)
	}
	// GetCommandSet found & not found
	got, err := ad.GetCommandSet(ctx, "alpha")
	if err != nil || len(got.Commands) != 2 {
		t.Fatalf("GetCommandSet: %+v %v", got, err)
	}
	if _, err := ad.GetCommandSet(ctx, "missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
	// GetCommands found & not found
	cmds, err := ad.GetCommands(ctx, "alpha")
	if err != nil || len(cmds) != 2 {
		t.Fatalf("GetCommands: %v %v", cmds, err)
	}
	if _, err := ad.GetCommands(ctx, "missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
	// ReplaceCommands found & not found
	if err := ad.ReplaceCommands(ctx, "alpha", []string{"echo 3"}); err != nil {
		t.Fatalf("ReplaceCommands: %v", err)
	}
	if err := ad.ReplaceCommands(ctx, "missing", []string{"echo x"}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
	// UpdateCommandSet found & not found
	cs.Name = "alpha-v2"
	cs.Description = "desc2"
	cs.AuthorName = "Bob"
	cs.AuthorEmail = "bob@example.com"
	cs.Tags = []string{"ops"}
	if err := ad.UpdateCommandSet(ctx, "alpha", cs); err != nil {
		t.Fatalf("UpdateCommandSet: %v", err)
	}
	if err := ad.UpdateCommandSet(ctx, "missing", cs); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
	// UpdateCommandSetAndReplaceCommands found & not found
	cs.Commands = []string{"echo 4"}
	if err := ad.UpdateCommandSetAndReplaceCommands(ctx, "alpha-v2", cs); err != nil {
		t.Fatalf("UpdateCommandSetAndReplaceCommands: %v", err)
	}
	if err := ad.UpdateCommandSetAndReplaceCommands(ctx, "missing", cs); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
	// Versions: list, apply, delete
	vers, err := ad.ListVersionsByName(ctx, "alpha-v2")
	if err != nil || len(vers) == 0 {
		t.Fatalf("ListVersionsByName: %v %v", vers, err)
	}
	if err := ad.ApplyVersionByName(ctx, "alpha-v2", vers[len(vers)-1].Version); err != nil {
		t.Fatalf("ApplyVersionByName: %v", err)
	}
	if err := ad.DeleteVersionByName(ctx, "alpha-v2", vers[0].Version); err != nil {
		t.Fatalf("DeleteVersionByName: %v", err)
	}
	// DeleteCommandSet
	if err := ad.DeleteCommandSet(ctx, "alpha-v2"); err != nil {
		t.Fatalf("DeleteCommandSet: %v", err)
	}

	// Close & DB error branches on closed DB
	if err := ad.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := (&RegistryAdapterImpl{}).Close(); err != nil {
		t.Fatalf("Close nil: %v", err)
	}
	if _, err := ad.ListCommandSets(ctx); err == nil {
		t.Fatal("expected error on closed DB")
	}
	if _, err := ad.GetCommandSet(ctx, "a"); err == nil {
		t.Fatal("expected error on closed DB")
	}
	if _, err := ad.GetCommands(ctx, "a"); err == nil {
		t.Fatal("expected error on closed DB")
	}
	if err := ad.ReplaceCommands(ctx, "a", []string{"x"}); err == nil {
		t.Fatal("expected error on closed DB")
	}
	if err := ad.UpdateCommandSet(ctx, "a", cs); err == nil {
		t.Fatal("expected error on closed DB")
	}
	if err := ad.UpdateCommandSetAndReplaceCommands(ctx, "a", cs); err == nil {
		t.Fatal("expected error on closed DB")
	}
	if _, err := ad.ListVersionsByName(ctx, "a"); err == nil {
		t.Fatal("expected error on closed DB")
	}
}

func TestImportExportAndInstallerAdapters(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("KRNR_HOME", tmp)
	conn, err := db.InitDB()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	repo := registry.NewRepository(conn)
	if _, err := repo.CreateCommandSet("s1", nil, nil, nil, []string{"echo hi"}); err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	ieNil := NewImportExportAdapter(nil)
	if err := ieNil.Export(ctx, "s1", filepath.Join(tmp, "x.db")); err == nil {
		t.Fatal("expected error with nil db")
	}

	ie := NewImportExportAdapter(conn)
	setFile := filepath.Join(tmp, "set.db")
	dbFile := filepath.Join(tmp, "full.db")
	if err := ie.Export(ctx, "s1", setFile); err != nil {
		t.Fatalf("Export set: %v", err)
	}
	if err := ie.Export(ctx, "", dbFile); err != nil {
		t.Fatalf("Export db: %v", err)
	}
	if err := ie.ImportSet(ctx, setFile, "skip", true); err != nil {
		t.Fatalf("ImportSet: %v", err)
	}
	_ = conn.Close()
	if err := ie.ImportDB(ctx, dbFile, true); err != nil {
		t.Fatalf("ImportDB: %v", err)
	}

	inst := NewInstallerAdapter()
	srcBin := filepath.Join(tmp, "fakebin")
	_ = os.WriteFile(srcBin, []byte("bin"), 0o755)
	if _, err := inst.Install(ctx, install.Options{From: srcBin, Path: filepath.Join(tmp, "bin")}); err != nil {
		t.Fatalf("Install: %v", err)
	}
	if _, err := inst.Uninstall(ctx); err != nil {
		t.Fatalf("Uninstall: %v", err)
	}
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("read fail") }
func (errReader) Close() error             { return nil }

type errRunner struct{}

func (errRunner) Execute(ctx context.Context, cmd string, shell string, stdin io.Reader, stdout, stderr io.Writer) error {
	return errors.New("boom")
}

func TestExecutorAdapterExtraBranches(t *testing.T) {
	// runHandleImpl WriteInput when stdin is nil and non-nil, plus Cancel
	ctx, cancel := context.WithCancel(context.Background())
	h := &runHandleImpl{ch: make(chan RunEvent), cancel: cancel}
	if _, err := h.WriteInput([]byte("x")); err == nil {
		t.Fatal("expected error when stdin is nil")
	}
	r, w := io.Pipe()
	h.setStdin(w)
	go func() {
		buf := make([]byte, 4)
		_, _ = r.Read(buf)
		_ = r.Close()
	}()
	if n, err := h.WriteInput([]byte("hi")); err != nil || n != 2 {
		t.Fatalf("WriteInput: %d %v", n, err)
	}
	_ = w.Close()
	h.Cancel()
	<-ctx.Done()

	// Runner returning error
	ad := NewExecutorAdapter(errRunner{})
	rh, err := ad.Run(context.Background(), "t", []string{"fail"})
	if err != nil {
		t.Fatal(err)
	}
	var gotErr bool
	for ev := range rh.Events() {
		if ev.Err != nil {
			gotErr = true
		}
	}
	if !gotErr {
		t.Fatal("expected error event")
	}

	// streamOutput with canceled ctx & read error
	cctx, ccancel := context.WithCancel(context.Background())
	ccancel()
	ch := make(chan RunEvent, 4)
	streamOutput(cctx, io.NopCloser(strings.NewReader("abc")), ch)

	ch2 := make(chan RunEvent, 4)
	streamOutput(context.Background(), errReader{}, ch2)
	if ev := <-ch2; ev.Err == nil {
		t.Fatal("expected read error event")
	}

	// flushEscBuf empty, whitespace-only, non-empty
	ch3 := make(chan RunEvent, 4)
	flushEscBuf("", ch3)
	flushEscBuf("\r\n", ch3)
	flushEscBuf("hello\r\n", ch3)
	if ev := <-ch3; ev.Line != "hello" {
		t.Fatalf("unexpected flushed line: %q", ev.Line)
	}

	// emitChunkLines with blank lines and trailing incomplete escape
	ch4 := make(chan RunEvent, 4)
	tail := emitChunkLines("\n\r\nhi\n\x1b[3", ch4)
	if tail != "\x1b[3" {
		t.Fatalf("unexpected tail: %q", tail)
	}
	if ev := <-ch4; ev.Line != "hi" {
		t.Fatalf("unexpected line: %q", ev.Line)
	}

	// trailingIncompleteEscape > 1024 bytes and single trailing ESC
	if got := trailingIncompleteEscape("abc\x1b"); got != "\x1b" {
		t.Fatalf("unexpected single ESC: %q", got)
	}
	long := "\x1b" + strings.Repeat("a", 1200)
	if got := trailingIncompleteEscape(long); len(got) != 1024 {
		t.Fatalf("expected 1024 cap, got %d", len(got))
	}
}

func TestFDReaderRead(t *testing.T) {
	fr := &fdReader{r: strings.NewReader("ok"), fd: 0}
	buf := make([]byte, 2)
	n, err := fr.Read(buf)
	if err != nil || n != 2 || string(buf) != "ok" {
		t.Fatalf("fdReader.Read: %d %q %v", n, string(buf), err)
	}
}
