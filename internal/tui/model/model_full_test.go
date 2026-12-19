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
	sets       map[string]adapters.CommandSetSummary
	listErr    error
	getErr     error
	cmdsErr    error
	closed     bool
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
func (s *stubReg) ApplyVersionByName(_ context.Context, _ string, _ int) error { return nil }
func (s *stubReg) DeleteVersionByName(_ context.Context, _ string, _ int) error { return nil }
func (s *stubReg) Close() error { s.closed = true; return nil }

type stubExec struct{}

func (stubExec) Run(_ context.Context, _ string, cmds []string) (adapters.RunHandle, error) {
	return FakeRunHandle(cmds, 0), nil
}

type stubIE struct{}

func (stubIE) Export(_ context.Context, _, _ string) error       { return nil }
func (stubIE) ImportSet(_ context.Context, _, _ string, _ bool) error { return nil }
func (stubIE) ImportDB(_ context.Context, _ string, _ bool) error { return nil }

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
	if err := m.RefreshList(ctx); err != nil {
		t.Fatal(err)
	}
	if len(m.ListCached()) != 1 {
		t.Fatal("expected 1 cached")
	}
	if _, err := m.FindByName("one"); err != nil {
		t.Fatal(err)
	}
	if _, err := m.FindByName("nope"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
	reg.listErr = errors.New("list fail")
	if err := m.RefreshList(ctx); err == nil {
		t.Fatal("expected list error")
	}
	reg.listErr = nil

	// GetCommandSet, Run, RunCommands
	if _, err := m.GetCommandSet(ctx, "one"); err != nil {
		t.Fatal(err)
	}
	h, err := m.Run(ctx, "one", nil)
	if err != nil {
		t.Fatal(err)
	}
	for range h.Events() {
	}
	reg.cmdsErr = errors.New("cmds fail")
	if _, err := m.Run(ctx, "one", nil); err == nil {
		t.Fatal("expected cmds error")
	}
	reg.cmdsErr = nil

	h2, err := m.RunCommands(ctx, "one", []string{"echo 2"})
	if err != nil {
		t.Fatal(err)
	}
	for range h2.Events() {
	}

	// Mutations & versions
	if err := m.ReplaceCommands(ctx, "one", []string{"echo 3"}); err != nil {
		t.Fatal(err)
	}
	if err := m.UpdateCommandSet(ctx, "one", adapters.CommandSetSummary{Name: "one"}); err != nil {
		t.Fatal(err)
	}
	if err := m.UpdateCommandSetAndReplaceCommands(ctx, "one", adapters.CommandSetSummary{Name: "one", Commands: []string{"echo 4"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := m.ListVersions(ctx, "one"); err != nil {
		t.Fatal(err)
	}
	if err := m.ApplyVersion(ctx, "one", 1); err != nil {
		t.Fatal(err)
	}
	if err := m.DeleteVersion(ctx, "one", 1); err != nil {
		t.Fatal(err)
	}

	// Export / ImportSet / ImportDB / Install / Uninstall
	if err := m.Export(ctx, "one", "out.db"); err != nil {
		t.Fatal(err)
	}
	if err := m.Export(ctx, "missing", "out.db"); err == nil {
		t.Fatal("expected missing set error")
	}
	if err := m.ImportSet(ctx, "in.db", "rename", false); err != nil {
		t.Fatal(err)
	}
	if err := m.ImportDB(ctx, "in.db", true); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Install(ctx, install.Options{}); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Uninstall(ctx); err != nil {
		t.Fatal(err)
	}

	// Nil adapter error paths
	mNil := New(nil, nil, nil, nil)
	if err := mNil.Export(ctx, "one", "x"); err == nil {
		t.Fatal("expected nil impExp error")
	}
	if err := mNil.ImportSet(ctx, "x", "rename", false); err == nil {
		t.Fatal("expected nil impExp error")
	}
	if err := mNil.ImportDB(ctx, "x", false); err == nil {
		t.Fatal("expected nil impExp error")
	}
	if _, err := mNil.Install(ctx, install.Options{}); err == nil {
		t.Fatal("expected nil installer error")
	}
	if _, err := mNil.Uninstall(ctx); err == nil {
		t.Fatal("expected nil installer error")
	}
	if err := mNil.ReopenDB(ctx); err == nil {
		t.Fatal("expected nil registry error")
	}
	if err := mNil.Close(); err != nil {
		t.Fatal(err)
	}

	// ReopenDB on fake registry (non-*RegistryAdapterImpl)
	if err := m.ReopenDB(ctx); err != nil {
		t.Fatal(err)
	}
	// Close on stubReg (with Close) and on real non-Closer
	if err := m.Close(); err != nil || !reg.closed {
		t.Fatal("expected stubReg Close called")
	}

	// Save branches: sanitized name, empty, invalid control char, duplicate, registry error, ok
	if err := m.Save(ctx, adapters.CommandSetSummary{Name: "\x00"}); err == nil {
		t.Fatal("expected empty after sanitize")
	}
	if err := m.Save(ctx, adapters.CommandSetSummary{Name: "   "}); err == nil {
		t.Fatal("expected empty name error")
	}
	if err := m.Save(ctx, adapters.CommandSetSummary{Name: "bad\xffname"}); err == nil {
		t.Fatal("expected control char error")
	}
	if err := m.Save(ctx, adapters.CommandSetSummary{Name: "one"}); err == nil {
		t.Fatal("expected duplicate error")
	}
	reg.getErr = errors.New("db err")
	if err := m.Save(ctx, adapters.CommandSetSummary{Name: "two"}); err == nil {
		t.Fatal("expected get error")
	}
	reg.getErr = nil
	if err := m.Save(ctx, adapters.CommandSetSummary{Name: "hello​world"}); err != nil {
		t.Fatalf("expected sanitized save ok, got %v", err)
	}
	if err := m.Delete(ctx, "one"); err != nil {
		t.Fatal(err)
	}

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
	if err != nil {
		t.Fatal(err)
	}
	realAd := adapters.NewRegistryAdapter(registry.NewRepository(conn))
	mReal := New(realAd, nil, nil, nil)
	if err := mReal.ReopenDB(ctx); err != nil {
		t.Fatalf("ReopenDB real: %v", err)
	}
	origInit := initDB
	initDB = func() (*sql.DB, error) { return nil, errors.New("init fail") }
	if err := mReal.ReopenDB(ctx); err == nil {
		t.Fatal("expected initDB error")
	}
	initDB = origInit
	_ = mReal.Close()

	// Close when registry does NOT implement Close
	type noCloseReg struct{ adapters.RegistryAdapter }
	mNoClose := New(noCloseReg{}, nil, nil, nil)
	if err := mNoClose.Close(); err != nil {
		t.Fatal(err)
	}
	_ = filepath.Join(tmp, "unused")
}
