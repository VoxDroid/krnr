package model

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/VoxDroid/krnr/internal/db"
	"github.com/VoxDroid/krnr/internal/install"
	"github.com/VoxDroid/krnr/internal/registry"
	"github.com/VoxDroid/krnr/internal/tui/adapters"
)

type stubReg struct {
	sets    map[string]adapters.CommandSetSummary
	listErr error
	getErr  error
	cmdsErr error
	closed  bool
}

func (s *stubReg) ListCommandSets(_ context.Context) ([]adapters.CommandSetSummary, error) {
	if s.listErr != nil {
		return nil, s.listErr
	}
	var out []adapters.CommandSetSummary
	for _, v := range s.sets {
		out = append(out, v)
	}
	return out, nil
}
func (s *stubReg) GetCommandSet(_ context.Context, name string) (adapters.CommandSetSummary, error) {
	if s.getErr != nil {
		return adapters.CommandSetSummary{}, s.getErr
	}
	v, ok := s.sets[name]
	if !ok {
		return adapters.CommandSetSummary{}, adapters.ErrNotFound
	}
	return v, nil
}
func (s *stubReg) GetCommands(_ context.Context, name string) ([]string, error) {
	if s.cmdsErr != nil {
		return nil, s.cmdsErr
	}
	v, ok := s.sets[name]
	if !ok {
		return nil, adapters.ErrNotFound
	}
	return v.Commands, nil
}
func (s *stubReg) SaveCommandSet(_ context.Context, cs adapters.CommandSetSummary) error {
	s.sets[cs.Name] = cs
	return nil
}
func (s *stubReg) DeleteCommandSet(_ context.Context, name string) error {
	delete(s.sets, name)
	return nil
}
func (s *stubReg) ReplaceCommands(_ context.Context, name string, commands []string) error {
	v := s.sets[name]
	v.Commands = commands
	s.sets[name] = v
	return nil
}
func (s *stubReg) UpdateCommandSet(_ context.Context, oldName string, cs adapters.CommandSetSummary) error {
	delete(s.sets, oldName)
	s.sets[cs.Name] = cs
	return nil
}
func (s *stubReg) UpdateCommandSetAndReplaceCommands(_ context.Context, oldName string, cs adapters.CommandSetSummary) error {
	delete(s.sets, oldName)
	s.sets[cs.Name] = cs
	return nil
}
func (s *stubReg) ListVersionsByName(_ context.Context, _ string) ([]adapters.Version, error) {
	return []adapters.Version{{Version: 1}}, nil
}
func (s *stubReg) ApplyVersionByName(_ context.Context, _ string, _ int) error  { return nil }
func (s *stubReg) DeleteVersionByName(_ context.Context, _ string, _ int) error { return nil }
func (s *stubReg) Close() error                                                 { s.closed = true; return nil }

type stubExec struct{}

func (stubExec) Run(_ context.Context, _ string, cmds []string) (adapters.RunHandle, error) {
	return FakeRunHandle(cmds, 0), nil
}

type stubIE struct{}

func (stubIE) Export(_ context.Context, _, _ string) error            { return nil }
func (stubIE) ImportSet(_ context.Context, _, _ string, _ bool) error { return nil }
func (stubIE) ImportDB(_ context.Context, _ string, _ bool) error     { return nil }

type stubInst struct{}

func (stubInst) Install(_ context.Context, _ install.Options) ([]string, error) {
	return []string{"ok"}, nil
}
func (stubInst) Uninstall(_ context.Context) ([]string, error) {
	return []string{"removed"}, nil
}

func TestUIModelFullCoverage(t *testing.T) {
	ctx := context.Background()
	reg := &stubReg{sets: map[string]adapters.CommandSetSummary{
		"one": {Name: "one", Commands: []string{"echo 1"}},
	}}
	m := New(reg, stubExec{}, stubIE{}, stubInst{})

	// RefreshList ok & error
	requireNoErr(t, m.RefreshList(ctx), "unexpected error")
	requireTrue(t, !(len(m.ListCached()) != 1), "check failed")
	{
		_, err := m.FindByName("one")
		requireNoErr(t, err, "unexpected error")
	}
	{
		_, err := m.FindByName("nope")
		requireTrue(t, errors.Is(err, ErrNotFound), "expected error")
	}
	reg.listErr = errors.New("list fail")
	requireErr(t, m.RefreshList(ctx), "expected error")
	reg.listErr = nil

	// GetCommandSet, Run, RunCommands
	{
		_, err := m.GetCommandSet(ctx, "one")
		requireNoErr(t, err, "unexpected error")
	}
	h, err := m.Run(ctx, "one", nil)
	requireNoErr(t, err, "unexpected error")
	for range h.Events() {
	}
	reg.cmdsErr = errors.New("cmds fail")
	{
		_, err := m.Run(ctx, "one", nil)
		requireErr(t, err, "expected error")
	}
	reg.cmdsErr = nil

	h2, err := m.RunCommands(ctx, "one", []string{"echo 2"})
	requireNoErr(t, err, "unexpected error")
	for range h2.Events() {
	}

	// Mutations & versions
	requireNoErr(t, m.ReplaceCommands(ctx, "one", []string{"echo 3"}), "unexpected error")
	requireNoErr(t, m.UpdateCommandSet(ctx, "one", adapters.CommandSetSummary{Name: "one"}), "unexpected error")
	requireNoErr(t, m.UpdateCommandSetAndReplaceCommands(ctx, "one", adapters.CommandSetSummary{Name: "one", Commands: []string{"echo 4"}}), "unexpected error")
	{
		_, err := m.ListVersions(ctx, "one")
		requireNoErr(t, err, "unexpected error")
	}
	requireNoErr(t, m.ApplyVersion(ctx, "one", 1), "unexpected error")
	requireNoErr(t, m.DeleteVersion(ctx, "one", 1), "unexpected error")

	// Export / ImportSet / ImportDB / Install / Uninstall
	requireNoErr(t, m.Export(ctx, "one", "out.db"), "unexpected error")
	requireErr(t, m.Export(ctx, "missing", "out.db"), "expected error")
	requireNoErr(t, m.ImportSet(ctx, "in.db", "rename", false), "unexpected error")
	requireNoErr(t, m.ImportDB(ctx, "in.db", true), "unexpected error")
	{
		_, err := m.Install(ctx, install.Options{})
		requireNoErr(t, err, "unexpected error")
	}
	{
		_, err := m.Uninstall(ctx)
		requireNoErr(t, err, "unexpected error")
	}

	// Nil adapter error paths
	mNil := New(nil, nil, nil, nil)
	requireErr(t, mNil.Export(ctx, "one", "x"), "expected error")
	requireErr(t, mNil.ImportSet(ctx, "x", "rename", false), "expected error")
	requireErr(t, mNil.ImportDB(ctx, "x", false), "expected error")
	{
		_, err := mNil.Install(ctx, install.Options{})
		requireErr(t, err, "expected error")
	}
	{
		_, err := mNil.Uninstall(ctx)
		requireErr(t, err, "expected error")
	}
	requireErr(t, mNil.ReopenDB(ctx), "expected error")
	requireNoErr(t, mNil.Close(), "unexpected error")

	// ReopenDB on fake registry (non-*RegistryAdapterImpl)
	requireNoErr(t, m.ReopenDB(ctx), "unexpected error")
	// Close on stubReg (with Close) and on real non-Closer
	{
		err := m.Close()
		requireTrue(t, !(err != nil || !reg.closed), "check failed")
	}

	// Save branches: sanitized name, empty, invalid control char, duplicate, registry error, ok
	requireErr(t, m.Save(ctx, adapters.CommandSetSummary{Name: "\x00"}), "expected error")
	requireErr(t, m.Save(ctx, adapters.CommandSetSummary{Name: "   "}), "expected error")
	requireErr(t, m.Save(ctx, adapters.CommandSetSummary{Name: "bad\xffname"}), "expected error")
	requireErr(t, m.Save(ctx, adapters.CommandSetSummary{Name: "one"}), "expected error")
	reg.getErr = errors.New("db err")
	requireErr(t, m.Save(ctx, adapters.CommandSetSummary{Name: "two"}), "expected error")
	reg.getErr = nil
	requireNoErr(t, m.Save(ctx, adapters.CommandSetSummary{Name: "hello​world"}), "unexpected error")
	requireNoErr(t, m.Delete(ctx, "one"), "unexpected error")

	// FakeRunHandle with delay, Cancel, WriteInput
	fh := FakeRunHandle([]string{"a"}, time.Millisecond)
	fh.Cancel()
	if n, err := fh.WriteInput([]byte("hi")); err != nil || n != 2 {
		t.Fatalf("FakeRunHandle WriteInput: %d %v", n, err)
	}
	for range fh.Events() {
	}

	// ReopenDB with concrete *RegistryAdapterImpl and initDB error
	tmp := t.TempDir()
	t.Setenv("KRNR_HOME", tmp)
	conn, err := db.InitDB()
	requireNoErr(t, err, "unexpected error")
	realAd := adapters.NewRegistryAdapter(registry.NewRepository(conn))
	mReal := New(realAd, nil, nil, nil)
	requireNoErr(t, mReal.ReopenDB(ctx), "unexpected error")
	origInit := initDB
	initDB = func() (*sql.DB, error) { return nil, errors.New("init fail") }
	requireErr(t, mReal.ReopenDB(ctx), "expected error")
	initDB = origInit
	_ = mReal.Close()

	// Close when registry does NOT implement Close
	type noCloseReg struct{ adapters.RegistryAdapter }
	mNoClose := New(noCloseReg{}, nil, nil, nil)
	requireNoErr(t, mNoClose.Close(), "unexpected error")
	_ = filepath.Join(tmp, "unused")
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
