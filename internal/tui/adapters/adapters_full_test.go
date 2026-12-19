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
	requireNoErr(t, err, "unexpected error")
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
	requireNoErr(t, ad.SaveCommandSet(ctx, cs), "unexpected error")
	// List
	list, err := ad.ListCommandSets(ctx)
	requireTrue(t, !(err != nil || len(list) != 1), "check failed")
	// GetCommandSet found & not found
	got, err := ad.GetCommandSet(ctx, "alpha")
	requireTrue(t, !(err != nil || len(got.Commands) != 2), "check failed")
	{
		_, err := ad.GetCommandSet(ctx, "missing")
		requireTrue(t, errors.Is(err, ErrNotFound), "expected error")
	}
	// GetCommands found & not found
	cmds, err := ad.GetCommands(ctx, "alpha")
	requireTrue(t, !(err != nil || len(cmds) != 2), "check failed")
	{
		_, err := ad.GetCommands(ctx, "missing")
		requireTrue(t, errors.Is(err, ErrNotFound), "expected error")
	}
	// ReplaceCommands found & not found
	requireNoErr(t, ad.ReplaceCommands(ctx, "alpha", []string{"echo 3"}), "unexpected error")
	{
		err := ad.ReplaceCommands(ctx, "missing", []string{"echo x"})
		requireTrue(t, !(!errors.Is(err, ErrNotFound)), "check failed")
	}
	// UpdateCommandSet found & not found
	cs.Name = "alpha-v2"
	cs.Description = "desc2"
	cs.AuthorName = "Bob"
	cs.AuthorEmail = "bob@example.com"
	cs.Tags = []string{"ops"}
	requireNoErr(t, ad.UpdateCommandSet(ctx, "alpha", cs), "unexpected error")
	{
		err := ad.UpdateCommandSet(ctx, "missing", cs)
		requireTrue(t, !(!errors.Is(err, ErrNotFound)), "check failed")
	}
	// UpdateCommandSetAndReplaceCommands found & not found
	cs.Commands = []string{"echo 4"}
	requireNoErr(t, ad.UpdateCommandSetAndReplaceCommands(ctx, "alpha-v2", cs), "unexpected error")
	{
		err := ad.UpdateCommandSetAndReplaceCommands(ctx, "missing", cs)
		requireTrue(t, !(!errors.Is(err, ErrNotFound)), "check failed")
	}
	// Versions: list, apply, delete
	vers, err := ad.ListVersionsByName(ctx, "alpha-v2")
	requireTrue(t, !(err != nil || len(vers) == 0), "check failed")
	requireNoErr(t, ad.ApplyVersionByName(ctx, "alpha-v2", vers[len(vers)-1].Version), "unexpected error")
	requireNoErr(t, ad.DeleteVersionByName(ctx, "alpha-v2", vers[0].Version), "unexpected error")
	// DeleteCommandSet
	requireNoErr(t, ad.DeleteCommandSet(ctx, "alpha-v2"), "unexpected error")

	// Close & DB error branches on closed DB
	requireNoErr(t, ad.Close(), "unexpected error")
	requireNoErr(t, (&RegistryAdapterImpl{}).Close(), "unexpected error")
	{
		_, err := ad.ListCommandSets(ctx)
		requireErr(t, err, "expected error")
	}
	{
		_, err := ad.GetCommandSet(ctx, "a")
		requireErr(t, err, "expected error")
	}
	{
		_, err := ad.GetCommands(ctx, "a")
		requireErr(t, err, "expected error")
	}
	requireErr(t, ad.ReplaceCommands(ctx, "a", []string{"x"}), "expected error")
	requireErr(t, ad.UpdateCommandSet(ctx, "a", cs), "expected error")
	requireErr(t, ad.UpdateCommandSetAndReplaceCommands(ctx, "a", cs), "expected error")
	{
		_, err := ad.ListVersionsByName(ctx, "a")
		requireErr(t, err, "expected error")
	}
}

func TestImportExportAndInstallerAdapters(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("KRNR_HOME", tmp)
	conn, err := db.InitDB()
	requireNoErr(t, err, "unexpected error")
	defer func() { _ = conn.Close() }()
	repo := registry.NewRepository(conn)
	{
		_, err := repo.CreateCommandSet("s1", nil, nil, nil, []string{"echo hi"})
		requireNoErr(t, err, "unexpected error")
	}

	ctx := context.Background()
	ieNil := NewImportExportAdapter(nil)
	requireErr(t, ieNil.Export(ctx, "s1", filepath.Join(tmp, "x.db")), "expected error")

	ie := NewImportExportAdapter(conn)
	setFile := filepath.Join(tmp, "set.db")
	dbFile := filepath.Join(tmp, "full.db")
	requireNoErr(t, ie.Export(ctx, "s1", setFile), "unexpected error")
	requireNoErr(t, ie.Export(ctx, "", dbFile), "unexpected error")
	requireNoErr(t, ie.ImportSet(ctx, setFile, "skip", true), "unexpected error")
	_ = conn.Close()
	requireNoErr(t, ie.ImportDB(ctx, dbFile, true), "unexpected error")

	inst := NewInstallerAdapter()
	srcBin := filepath.Join(tmp, "fakebin")
	_ = os.WriteFile(srcBin, []byte("bin"), 0o755)
	{
		_, err := inst.Install(ctx, install.Options{From: srcBin, Path: filepath.Join(tmp, "bin")})
		requireNoErr(t, err, "unexpected error")
	}
	{
		_, err := inst.Uninstall(ctx)
		requireNoErr(t, err, "unexpected error")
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
	{
		_, err := h.WriteInput([]byte("x"))
		requireErr(t, err, "expected error")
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
	requireNoErr(t, err, "unexpected error")
	var gotErr bool
	for ev := range rh.Events() {
		if ev.Err != nil {
			gotErr = true
		}
	}
	requireTrue(t, !(!gotErr), "check failed")

	// streamOutput with canceled ctx & read error
	cctx, ccancel := context.WithCancel(context.Background())
	ccancel()
	ch := make(chan RunEvent, 4)
	streamOutput(cctx, io.NopCloser(strings.NewReader("abc")), ch)

	ch2 := make(chan RunEvent, 4)
	streamOutput(context.Background(), errReader{}, ch2)
	{
		ev := <-ch2
		requireTrue(t, !(ev.Err == nil), "check failed")
	}

	// flushEscBuf empty, whitespace-only, non-empty
	ch3 := make(chan RunEvent, 4)
	flushEscBuf(context.Background(), "", ch3)
	flushEscBuf(context.Background(), "\r\n", ch3)
	flushEscBuf(context.Background(), "hello\r\n", ch3)
	{
		ev := <-ch3
		requireTrue(t, !(ev.Line != "hello"), "check failed")
	}

	// emitChunkLines with blank lines and trailing incomplete escape
	ch4 := make(chan RunEvent, 4)
	tail := emitChunkLines(context.Background(), "\n\r\nhi\n\x1b[3", ch4)
	requireTrue(t, !(tail != "\x1b[3"), "check failed")
	{
		ev := <-ch4
		requireTrue(t, !(ev.Line != "hi"), "check failed")
	}

	// trailingIncompleteEscape > 1024 bytes and single trailing ESC
	{
		got := trailingIncompleteEscape("abc\x1b")
		requireTrue(t, !(got != "\x1b"), "check failed")
	}
	long := "\x1b" + strings.Repeat("a", 1200)
	{
		got := trailingIncompleteEscape(long)
		requireTrue(t, got == "", "oversized incomplete escape should be dropped")
	}
}

func TestFDReaderRead(t *testing.T) {
	fr := &fdReader{r: strings.NewReader("ok"), fd: 0}
	buf := make([]byte, 2)
	n, err := fr.Read(buf)
	requireTrue(t, !(err != nil || n != 2 || string(buf) != "ok"), "check failed")
}

func requireNoErr(t *testing.T, err error, ctx string) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: %v", ctx, err)
	}
}

func requireErr(t *testing.T, err error, ctx string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error: %s", ctx)
	}
}

func requireTrue(t *testing.T, cond bool, ctx string) {
	t.Helper()
	if !cond {
		t.Fatalf("assertion failed: %s", ctx)
	}
}

type blockUntilCancelRunner struct{ started chan struct{} }

func (b *blockUntilCancelRunner) Execute(ctx context.Context, _ string, _ string, _ io.Reader, _ io.Writer, _ io.Writer) error {
	close(b.started)
	<-ctx.Done()
	return ctx.Err()
}

func TestExecutorAdapterContextCancel(t *testing.T) {
	started := make(chan struct{})
	ea := NewExecutorAdapter(&blockUntilCancelRunner{started: started})
	ctx, cancel := context.WithCancel(context.Background())
	rh, err := ea.Run(ctx, "cancel-test", []string{"sleep"})
	requireNoErr(t, err, "Run")
	<-started
	cancel()
	for range rh.Events() {
	}
}
