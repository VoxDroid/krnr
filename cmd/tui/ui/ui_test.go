package ui

import (
	"context"
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/VoxDroid/krnr/internal/install"
	"github.com/VoxDroid/krnr/internal/tui/adapters"
	modelpkg "github.com/VoxDroid/krnr/internal/tui/model"
)

type fakeReg struct {
	sets      []adapters.CommandSetSummary
	listErr   error
	saveErr   error
	delErr    error
	verErr    error
	applyErr  error
	delVerErr error
	versions  []adapters.Version
}

func (f *fakeReg) ListCommandSets(_ context.Context) ([]adapters.CommandSetSummary, error) {
	if f.listErr != nil {
		return nil, f.listErr
	}
	return f.sets, nil
}
func (f *fakeReg) GetCommandSet(_ context.Context, name string) (adapters.CommandSetSummary, error) {
	for _, s := range f.sets {
		if s.Name == name {
			return s, nil
		}
	}
	return adapters.CommandSetSummary{}, adapters.ErrNotFound
}
func (f *fakeReg) GetCommands(_ context.Context, name string) ([]string, error) {
	cs, err := f.GetCommandSet(context.Background(), name)
	if err != nil {
		return nil, err
	}
	return cs.Commands, nil
}
func (f *fakeReg) SaveCommandSet(_ context.Context, cs adapters.CommandSetSummary) error {
	if f.saveErr != nil {
		return f.saveErr
	}
	f.sets = append(f.sets, cs)
	return nil
}
func (f *fakeReg) DeleteCommandSet(_ context.Context, name string) error {
	if f.delErr != nil {
		return f.delErr
	}
	var next []adapters.CommandSetSummary
	for _, s := range f.sets {
		if s.Name != name {
			next = append(next, s)
		}
	}
	f.sets = next
	return nil
}
func (f *fakeReg) ReplaceCommands(_ context.Context, _ string, _ []string) error { return nil }
func (f *fakeReg) UpdateCommandSet(_ context.Context, oldName string, cs adapters.CommandSetSummary) error {
	for i, s := range f.sets {
		if s.Name == oldName {
			f.sets[i] = cs
		}
	}
	return nil
}
func (f *fakeReg) UpdateCommandSetAndReplaceCommands(_ context.Context, oldName string, cs adapters.CommandSetSummary) error {
	if f.saveErr != nil {
		return f.saveErr
	}
	for i, s := range f.sets {
		if s.Name == oldName {
			f.sets[i] = cs
		}
	}
	return nil
}
func (f *fakeReg) ListVersionsByName(_ context.Context, _ string) ([]adapters.Version, error) {
	if f.verErr != nil {
		return nil, f.verErr
	}
	return f.versions, nil
}
func (f *fakeReg) ApplyVersionByName(_ context.Context, _ string, _ int) error { return f.applyErr }
func (f *fakeReg) DeleteVersionByName(_ context.Context, _ string, _ int) error {
	return f.delVerErr
}

type fakeExec struct {
	err    error
	handle adapters.RunHandle
}

func (e *fakeExec) Run(_ context.Context, _ string, cmds []string) (adapters.RunHandle, error) {
	if e.err != nil {
		return nil, e.err
	}
	if e.handle != nil {
		return e.handle, nil
	}
	return modelpkg.FakeRunHandle(cmds, 0), nil
}

type fakeIE struct {
	expErr error
	impErr error
	dbErr  error
}

func (f *fakeIE) Export(_ context.Context, _, _ string) error            { return f.expErr }
func (f *fakeIE) ImportSet(_ context.Context, _, _ string, _ bool) error { return f.impErr }
func (f *fakeIE) ImportDB(_ context.Context, _ string, _ bool) error     { return f.dbErr }

type fakeInst struct {
	instErr   error
	uninstErr error
}

func (f *fakeInst) Install(_ context.Context, _ install.Options) ([]string, error) {
	if f.instErr != nil {
		return nil, f.instErr
	}
	return []string{"installed"}, nil
}
func (f *fakeInst) Uninstall(_ context.Context) ([]string, error) {
	if f.uninstErr != nil {
		return nil, f.uninstErr
	}
	return []string{"uninstalled"}, nil
}

type manualHandle struct {
	ch       chan adapters.RunEvent
	canceled bool
	written  string
}

func (m *manualHandle) Events() <-chan adapters.RunEvent { return m.ch }
func (m *manualHandle) Cancel()                          { m.canceled = true }
func (m *manualHandle) WriteInput(p []byte) (int, error) {
	m.written += string(p)
	return len(p), nil
}

func keyMsg(k string) tea.KeyMsg {
	switch k {
	case "enter":
		return tea.KeyMsg{Type: tea.KeyEnter}
	case "esc":
		return tea.KeyMsg{Type: tea.KeyEsc}
	case "tab":
		return tea.KeyMsg{Type: tea.KeyTab}
	case "shift+tab":
		return tea.KeyMsg{Type: tea.KeyShiftTab}
	case "backspace":
		return tea.KeyMsg{Type: tea.KeyBackspace}
	case "up":
		return tea.KeyMsg{Type: tea.KeyUp}
	case "down":
		return tea.KeyMsg{Type: tea.KeyDown}
	case "ctrl+c":
		return tea.KeyMsg{Type: tea.KeyCtrlC}
	case "ctrl+s":
		return tea.KeyMsg{Type: tea.KeyCtrlS}
	default:
		return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
	}
}

func typeStr(a *App, s string) {
	for _, r := range s {
		a.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
}

func TestStateHelpers(t *testing.T) {
	t.Setenv("KRNR_TEST_ENV", "prod")
	params := ExtractParams([]string{"deploy {{env}} --tag {{tag}} {{env}}"})
	if len(params) != 2 || params[0] != "env" || params[1] != "tag" {
		t.Fatalf("ExtractParams: %v", params)
	}
	sub := SubstituteParams([]string{"deploy {{env}} {{tag}} {{missing}}"}, map[string]string{
		"env": "env:KRNR_TEST_ENV",
		"tag": "v2",
	})
	if sub[0] != "deploy prod v2 {{missing}}" {
		t.Fatalf("SubstituteParams: %v", sub)
	}

	sets := []adapters.CommandSetSummary{
		{Name: "deploy", Description: "ship prod", Tags: []string{"ops", "release"}},
		{Name: "lint", Description: "go vet", Tags: []string{"dev"}},
	}
	if got := FilterSets(sets, ""); len(got) != 2 {
		t.Fatalf("empty filter: %d", len(got))
	}
	if got := FilterSets(sets, "#ops ship"); len(got) != 1 || got[0].Name != "deploy" {
		t.Fatalf("tag+text filter: %+v", got)
	}
	if got := FilterSets(sets, "#ops nonexistent"); len(got) != 0 {
		t.Fatalf("non-matching text filter: %+v", got)
	}
	if got := FilterSets(sets, "#missing"); len(got) != 0 {
		t.Fatalf("non-matching tag filter: %+v", got)
	}

	if got := ParseTags("  "); got != nil {
		t.Fatalf("empty ParseTags: %v", got)
	}
	if got := ParseTags("ops, , dev, ops"); len(got) != 2 {
		t.Fatalf("ParseTags: %v", got)
	}
	if got := SplitCommands("echo 1\n\n  echo 2  \n"); len(got) != 2 {
		t.Fatalf("SplitCommands: %v", got)
	}
	if maxInt(5, 2) != 5 || maxInt(2, 5) != 5 {
		t.Fatal("maxInt failed")
	}
}

func TestAppBrowseFilterThemeHelp(t *testing.T) {
	// Nil model edge case
	nilApp := NewModel(nil)
	nilApp.refreshRegistry()
	_ = nilApp.View()
	if nilApp.Init() != nil {
		t.Fatal("Init should return nil")
	}
	if NewProgram(nil) == nil {
		t.Fatal("NewProgram returned nil")
	}

	reg := &fakeReg{
		sets: []adapters.CommandSetSummary{
			{Name: "build", Description: "compile binary", AuthorName: "Vox", Tags: []string{"go", "ci"}, Commands: []string{"go build ./..."}},
			{Name: "deploy", Description: "ship {{env}}", Tags: []string{"ops"}, Commands: []string{"echo {{env}} {{region}}"}},
		},
	}
	m := modelpkg.New(reg, &fakeExec{}, &fakeIE{}, &fakeInst{})
	_ = m.RefreshList(context.Background())

	app := NewModelWithTheme(m, ThemeHighContrast)
	if app.Theme() != ThemeHighContrast || app.Mode() != ModeBrowse {
		t.Fatalf("unexpected theme/mode: %v %v", app.Theme(), app.Mode())
	}

	// WindowSize + unknown msg + stale runEventMsg + unknown mode
	app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	app.Update(struct{}{})
	app.Update(runEventMsg{runID: -99, ev: adapters.RunEvent{Line: "stale"}})
	_ = app.View()

	// Navigation j/k, reload, theme toggle
	app.Update(keyMsg("j"))
	app.Update(keyMsg("k"))
	app.Update(keyMsg("t"))
	if app.Theme() != ThemeAmber {
		t.Fatalf("expected ThemeAmber, got %v", app.Theme())
	}
	app.Update(keyMsg("t"))
	app.Update(keyMsg("R"))

	// Refresh error path
	reg.listErr = errors.New("boom")
	app.refreshRegistry()
	reg.listErr = nil

	// Filter mode
	app.Update(keyMsg("/"))
	typeStr(app, "deploy")
	_ = app.View()
	app.Update(keyMsg("backspace"))
	app.Update(keyMsg("enter"))
	_ = app.View()
	app.Update(keyMsg("/"))
	app.Update(keyMsg("esc"))

	// Cursor bounds & loadSelectedDetail fallback
	app.cursor = 99
	app.applyFilter()
	app.cursor = -1
	app.applyFilter()
	app.filtered = []adapters.CommandSetSummary{{Name: "ghost"}}
	app.cursor = 0
	app.loadSelectedDetail()
	app.filtered = nil
	app.loadSelectedDetail()
	app.syncFromCache()

	// Help mode
	app.Update(keyMsg("?"))
	if !strings.Contains(app.View(), "SHORTCUTS") {
		t.Fatal("help view missing")
	}
	app.Update(keyMsg("esc"))

	// Quit keys
	if _, cmd := app.Update(keyMsg("q")); cmd == nil {
		t.Fatal("expected quit cmd")
	}
	if _, cmd := app.Update(keyMsg("ctrl+c")); cmd == nil {
		t.Fatal("expected ctrl+c quit cmd")
	}
}

func TestAppEditorCreateAndEdit(t *testing.T) {
	reg := &fakeReg{
		sets: []adapters.CommandSetSummary{
			{Name: "alpha", Description: "first", Tags: []string{"ops"}, Commands: []string{"echo 1"}},
		},
	}
	m := modelpkg.New(reg, &fakeExec{}, &fakeIE{}, &fakeInst{})
	_ = m.RefreshList(context.Background())
	app := NewModel(m)

	// Create new: validation failures (empty name, empty commands, invalid control char, save error)
	app.Update(keyMsg("n"))
	_ = app.View()
	app.Update(keyMsg("ctrl+s")) // empty name
	if app.editorErr == "" {
		t.Fatal("expected empty name error")
	}
	typeStr(app, "beta")
	app.Update(keyMsg("ctrl+s")) // empty commands
	if app.editorErr == "" {
		t.Fatal("expected empty commands error")
	}
	// Focus navigation: tab, shift+tab, enter on non-commands, enter on commands, backspace
	app.Update(keyMsg("tab"))
	typeStr(app, "desc")
	app.Update(keyMsg("enter"))
	typeStr(app, "ops, ci")
	app.Update(keyMsg("tab"))
	app.editorCmds = "rm -rf /"
	app.Update(keyMsg("ctrl+s")) // ValidateCommand error
	if app.editorErr == "" {
		t.Fatal("expected invalid UTF-8 error")
	}
	_ = app.View()
	app.editorCmds = "echo ok"
	app.Update(keyMsg("enter"))
	typeStr(app, "echo two")
	app.Update(keyMsg("backspace"))
	app.Update(keyMsg("shift+tab"))
	app.Update(keyMsg("tab"))

	// Save error from repo
	reg.saveErr = errors.New("save fail")
	app.Update(keyMsg("ctrl+s"))
	if app.editorErr == "" {
		t.Fatal("expected save error")
	}
	reg.saveErr = nil

	// Save success with tags
	app.Update(keyMsg("ctrl+s"))
	if app.Mode() != ModeBrowse {
		t.Fatalf("expected ModeBrowse after save, got %v", app.Mode())
	}

	// Edit existing & cancel
	app.Update(keyMsg("e"))
	_ = app.View()
	app.Update(keyMsg("esc"))
	if app.Mode() != ModeBrowse {
		t.Fatal("expected ModeBrowse on esc")
	}

	// Edit existing & save
	app.Update(keyMsg("e"))
	app.Update(keyMsg("ctrl+s"))
	if app.Mode() != ModeBrowse {
		t.Fatal("expected ModeBrowse after edit save")
	}
}

func TestAppParamsAndRunConsole(t *testing.T) {
	mh := &manualHandle{ch: make(chan adapters.RunEvent, 4)}
	ex := &fakeExec{handle: mh}
	reg := &fakeReg{
		sets: []adapters.CommandSetSummary{
			{Name: "paramset", Commands: []string{"echo {{a}} {{b}}"}},
			{Name: "simple", Commands: []string{"echo hi"}},
		},
	}
	m := modelpkg.New(reg, ex, &fakeIE{}, &fakeInst{})
	_ = m.RefreshList(context.Background())
	app := NewModel(m)

	// Open params modal
	app.Update(keyMsg("enter"))
	if app.Mode() != ModeParams {
		t.Fatalf("expected ModeParams, got %v", app.Mode())
	}
	_ = app.View()
	typeStr(app, "val1")
	app.Update(keyMsg("backspace"))
	typeStr(app, "1")
	app.Update(keyMsg("tab"))
	app.Update(keyMsg("shift+tab"))
	app.Update(keyMsg("enter")) // advances to param 2
	typeStr(app, "val2")
	_, cmd := app.Update(keyMsg("enter")) // starts run
	if app.Mode() != ModeRun || cmd == nil {
		t.Fatalf("expected ModeRun, got %v", app.Mode())
	}

	// Test waitNextRunEvent directly
	mh.ch <- adapters.RunEvent{Line: "line 1"}
	evMsg := cmd()
	app.Update(evMsg)
	_ = app.View()

	// Send stdin while active
	typeStr(app, "yes")
	app.Update(keyMsg("backspace"))
	_, writeCmd := app.Update(keyMsg("enter"))
	if writeCmd != nil {
		writeCmd()
	}
	if !strings.Contains(mh.written, "ye\n") {
		t.Fatalf("expected stdin written, got %q", mh.written)
	}

	// Receive error event and closed event
	app.Update(runEventMsg{runID: app.runID, ev: adapters.RunEvent{Err: errors.New("cmd fail")}})
	app.Update(runEventMsg{runID: app.runID, closed: true})
	_ = app.View()

	// Scroll & close finished run
	app.Update(keyMsg("j"))
	app.Update(keyMsg("k"))
	app.runScroll = 99
	_ = app.View()
	app.Update(keyMsg("esc"))
	if app.Mode() != ModeBrowse {
		t.Fatal("expected ModeBrowse after run esc")
	}

	// Cancel active run with Ctrl+C
	app.Update(keyMsg("j")) // simple
	app.Update(keyMsg("r"))
	app.Update(keyMsg("ctrl+c"))
	if !mh.canceled || app.runActive {
		t.Fatal("expected run canceled")
	}
	app.Update(keyMsg("q"))

	// Params esc
	app.Update(keyMsg("k"))
	app.Update(keyMsg("enter"))
	app.Update(keyMsg("esc"))

	// Run start error
	ex.err = errors.New("exec boom")
	app.Update(keyMsg("j"))
	app.Update(keyMsg("r"))
	if !app.toastIsErr {
		t.Fatal("expected run error toast")
	}
	ex.err = nil

	// handleRunEvent when runHandle is nil
	app.runHandle = nil
	app.handleRunEvent(runEventMsg{runID: app.runID, ev: adapters.RunEvent{Line: "x"}})
}

func TestAppVersionsDeleteAndMenu(t *testing.T) {
	reg := &fakeReg{
		sets: []adapters.CommandSetSummary{
			{Name: "alpha", Commands: []string{"echo 1"}},
		},
		versions: []adapters.Version{
			{Version: 2, Operation: "update", CreatedAt: "2026-12-19", Commands: []string{"echo 2"}},
			{Version: 1, Operation: "create", CreatedAt: "2026-12-18", Commands: []string{"echo 1"}},
		},
	}
	ie := &fakeIE{}
	inst := &fakeInst{}
	m := modelpkg.New(reg, &fakeExec{}, ie, inst)
	_ = m.RefreshList(context.Background())
	app := NewModel(m)

	// Versions error
	reg.verErr = errors.New("ver fail")
	app.Update(keyMsg("v"))
	reg.verErr = nil

	// Versions drawer: navigate, empty render, rollback cancel & confirm (ok + err), delete version (ok + err)
	app.Update(keyMsg("v"))
	_ = app.View()
	app.Update(keyMsg("j"))
	app.Update(keyMsg("k"))
	app.Update(keyMsg("r")) // opens confirm
	_ = app.View()
	app.Update(keyMsg("n")) // cancel
	app.Update(keyMsg("r"))
	reg.applyErr = errors.New("rb fail")
	app.Update(keyMsg("y")) // error
	reg.applyErr = nil
	app.Update(keyMsg("v"))
	app.Update(keyMsg("r"))
	app.Update(keyMsg("y")) // ok

	app.Update(keyMsg("v"))
	app.Update(keyMsg("d"))
	reg.delVerErr = errors.New("dv fail")
	app.Update(keyMsg("y"))
	reg.delVerErr = nil
	app.Update(keyMsg("d"))
	app.Update(keyMsg("y"))
	app.versions = nil
	_ = app.View()
	app.Update(keyMsg("esc"))

	// Menu palette: navigate and exercise every single MenuAction
	app.Update(keyMsg("m"))
	app.Update(keyMsg("j"))
	_ = app.View()
	app.Update(keyMsg("k"))

	// 1. Export Set (ok, err, empty path, esc, no selection)
	app.activateMenu(MenuExportSet)
	_ = app.View()
	app.menuInput = "   "
	app.Update(keyMsg("enter")) // empty path
	app.Update(keyMsg("esc"))
	app.activateMenu(MenuExportSet)
	app.Update(keyMsg("backspace"))
	typeStr(app, "b")
	ie.expErr = errors.New("exp fail")
	app.Update(keyMsg("enter"))
	ie.expErr = nil
	app.activateMenu(MenuExportSet)
	app.Update(keyMsg("enter"))

	// 2. Export DB (ok & err)
	app.activateMenu(MenuExportDB)
	ie.expErr = errors.New("expdb fail")
	app.Update(keyMsg("enter"))
	ie.expErr = nil
	app.activateMenu(MenuExportDB)
	app.Update(keyMsg("enter"))

	// 3. Import Set (tab policy cycle, ok & err)
	app.activateMenu(MenuImportSet)
	app.Update(keyMsg("tab"))
	_ = app.View()
	typeStr(app, "in.db")
	ie.impErr = errors.New("imp fail")
	app.Update(keyMsg("enter"))
	ie.impErr = nil
	app.activateMenu(MenuImportSet)
	typeStr(app, "in.db")
	app.Update(keyMsg("enter"))

	// 4. Import DB (confirm ok & err)
	app.activateMenu(MenuImportDB)
	typeStr(app, "full.db")
	app.Update(keyMsg("enter")) // opens confirm
	ie.dbErr = errors.New("db fail")
	app.Update(keyMsg("y"))
	ie.dbErr = nil
	app.activateMenu(MenuImportDB)
	typeStr(app, "full.db")
	app.Update(keyMsg("enter"))
	app.Update(keyMsg("y"))

	// 5. Status (ok & err)
	origStatus := getInstallStatus
	getInstallStatus = func() (*install.Status, error) {
		return &install.Status{UserPath: "/u/krnr", SystemPath: "/s/krnr"}, nil
	}
	app.mode = ModeMenu
	app.activateMenu(MenuStatus)
	_ = app.View()
	getInstallStatus = func() (*install.Status, error) { return nil, errors.New("st fail") }
	app.activateMenu(MenuStatus)
	getInstallStatus = origStatus

	// 6. Install (ok & err)
	inst.instErr = errors.New("inst fail")
	app.activateMenu(MenuInstall)
	inst.instErr = nil
	app.activateMenu(MenuInstall)

	// 7. Uninstall (confirm ok & err)
	app.activateMenu(MenuUninstall)
	inst.uninstErr = errors.New("uninst fail")
	app.Update(keyMsg("y"))
	inst.uninstErr = nil
	app.activateMenu(MenuUninstall)
	app.Update(keyMsg("y"))

	// 8. ToggleTheme & Reload
	app.activateMenu(MenuToggleTheme)
	app.activateMenu(MenuReload)

	// Menu enter + esc
	app.Update(keyMsg("m"))
	app.Update(keyMsg("enter"))
	app.Update(keyMsg("esc"))
	app.Update(keyMsg("esc"))

	// Delete set (confirm err & ok)
	app.Update(keyMsg("d"))
	reg.delErr = errors.New("del fail")
	app.Update(keyMsg("y"))
	reg.delErr = nil
	app.Update(keyMsg("d"))
	app.Update(keyMsg("y"))

	// ExportSet with no selection
	app.hasDetail = false
	app.activateMenu(MenuExportSet)

	// Unknown ScreenMode fallback
	app.mode = ScreenMode(99)
	app.handleKey(keyMsg("x"))
}

func TestConfirmImportDBOverwriteReopenFailure(t *testing.T) {
	m := modelpkg.New(&fakeReg{listErr: errors.New("reopen fail")}, &fakeExec{}, &fakeIE{}, &fakeInst{})
	app := NewModel(m)
	app.openConfirm(ConfirmImportDBOverwrite, "Import", "Overwrite?", "src.db", 0, ModeBrowse)
	app.Update(keyMsg("y"))
	if !app.toastIsErr || app.mode != ModeBrowse {
		t.Fatalf("expected reopen failure toast in browse mode, got err=%v toast=%q mode=%v", app.toastIsErr, app.toast, app.mode)
	}
}

func TestAdversarialAudit2TUIBranches(t *testing.T) {
	m := modelpkg.New(&fakeReg{}, &fakeExec{}, &fakeIE{}, &fakeInst{})
	app := NewModel(m)
	app.Update(tea.WindowSizeMsg{Width: 40, Height: 12})

	// Empty filter message
	app.filterQuery = "nonexistent-xyz"
	app.filtered = nil
	if v := app.View(); !strings.Contains(v, "No sets match") {
		t.Fatalf("expected filter empty message, got %q", v)
	}

	// Narrow confirm hint (< 37 cols)
	app.openConfirm(ConfirmDeleteSet, "Delete", "Delete set?", "a", 0, ModeBrowse)
	if v := app.View(); !strings.Contains(v, "[y/Enter]") {
		t.Fatalf("expected compact confirm hint at 40x12, got %q", v)
	}

	// runMaxOut with toast + scroll down when lines exceed viewport
	app.mode = ModeRun
	app.runActive = false
	app.setToast("done", false)
	app.runLines = make([]string, 30)
	for i := range app.runLines {
		app.runLines[i] = "line"
	}
	app.runScroll = 0
	app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})
	if app.runScroll != 1 {
		t.Fatalf("expected runScroll=1, got %d", app.runScroll)
	}
	app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("k")})
	if app.runScroll != 0 {
		t.Fatalf("expected runScroll=0, got %d", app.runScroll)
	}
}
