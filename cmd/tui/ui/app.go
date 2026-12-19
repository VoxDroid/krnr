package ui

import (
	"context"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/VoxDroid/krnr/internal/executor"
	"github.com/VoxDroid/krnr/internal/install"
	"github.com/VoxDroid/krnr/internal/tui/adapters"
	modelpkg "github.com/VoxDroid/krnr/internal/tui/model"
)

// Async Bubble Tea messages.
type runEventMsg struct {
	runID  int
	ev     adapters.RunEvent
	closed bool
}

// App is the v2.0.0 Bubble Tea model for the krnr interactive workbench.
type App struct {
	uiModel *modelpkg.UIModel
	theme   Theme
	mode    ScreenMode
	width   int
	height  int

	// Browse & filter state
	allSets     []adapters.CommandSetSummary
	filtered    []adapters.CommandSetSummary
	cursor      int
	detail      adapters.CommandSetSummary
	hasDetail   bool
	filterQuery string

	// Toast status bar
	toast      string
	toastIsErr bool

	// Editor modal state (create or edit)
	editorIsNew   bool
	editorOldName string
	editorFocus   int // 0=name, 1=desc, 2=tags, 3=commands
	editorName    string
	editorDesc    string
	editorTags    string
	editorCmds    string
	editorErr     string

	// Parameter prompt state
	paramNames  []string
	paramValues []string
	paramFocus  int
	paramCmds   []string
	paramTarget string

	// Live runner state
	runID     int
	runName   string
	runHandle adapters.RunHandle
	runLines  []string
	runActive bool
	runErr    string
	runInput  string
	runScroll int

	// Versions drawer state
	versions      []adapters.Version
	versionCursor int

	// Actions menu & path input state
	menuCursor     int
	menuAction     MenuAction
	menuPrompt     string
	menuInput      string
	menuPolicyIdx  int
	statusSnapshot string

	// Confirmation modal state
	confirmKind    ConfirmKind
	confirmTitle   string
	confirmMessage string
	confirmTarget  string
	confirmVersion int
	confirmReturn  ScreenMode
}

var importPolicies = []string{"rename", "skip", "overwrite", "merge"}
var getInstallStatus = install.GetStatus

// NewModel constructs a ready-to-run v2.0.0 TUI App backed by uiModel.
func NewModel(uiModel *modelpkg.UIModel) *App {
	app := &App{
		uiModel: uiModel,
		theme:   NewTheme(ThemeAmber),
		mode:    ModeBrowse,
		width:   100,
		height:  30,
	}
	app.syncFromCache()
	return app
}

// NewModelWithTheme constructs an App with an explicit starting theme.
func NewModelWithTheme(uiModel *modelpkg.UIModel, themeName ThemeName) *App {
	app := NewModel(uiModel)
	app.theme = NewTheme(themeName)
	return app
}

// NewProgram constructs a Bubble Tea program with alt-screen enabled.
func NewProgram(uiModel *modelpkg.UIModel) *tea.Program {
	return tea.NewProgram(NewModel(uiModel), tea.WithAltScreen())
}

// Init implements tea.Model.
func (a *App) Init() tea.Cmd { return nil }

// Mode returns the current finite-state ScreenMode.
func (a *App) Mode() ScreenMode { return a.mode }

// Theme returns the active ThemeName.
func (a *App) Theme() ThemeName { return a.theme.Name }

func (a *App) setToast(msg string, isErr bool) {
	a.toast = msg
	a.toastIsErr = isErr
}

func (a *App) syncFromCache() {
	if a.uiModel == nil {
		a.allSets = nil
		a.filtered = nil
		a.hasDetail = false
		return
	}
	a.allSets = a.uiModel.ListCached()
	a.applyFilter()
}

func (a *App) applyFilter() {
	a.filtered = FilterSets(a.allSets, a.filterQuery)
	if len(a.filtered) == 0 {
		a.cursor = 0
		a.hasDetail = false
		a.detail = adapters.CommandSetSummary{}
		return
	}
	if a.cursor >= len(a.filtered) {
		a.cursor = len(a.filtered) - 1
	}
	if a.cursor < 0 {
		a.cursor = 0
	}
	a.loadSelectedDetail()
}

func (a *App) loadSelectedDetail() {
	if len(a.filtered) == 0 || a.cursor < 0 || a.cursor >= len(a.filtered) {
		a.hasDetail = false
		a.detail = adapters.CommandSetSummary{}
		return
	}
	sel := a.filtered[a.cursor]
	if a.uiModel != nil {
		if full, err := a.uiModel.GetCommandSet(context.Background(), sel.Name); err == nil {
			a.detail = full
			a.hasDetail = true
			return
		}
	}
	a.detail = sel
	a.hasDetail = true
}

func (a *App) refreshRegistry() bool {
	if a.uiModel == nil {
		return false
	}
	if err := a.uiModel.RefreshList(context.Background()); err != nil {
		a.setToast(fmt.Sprintf("Refresh failed: %v", err), true)
		return false
	}
	a.syncFromCache()
	return true
}

// Update implements tea.Model and dispatches events by ScreenMode.
func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch m := msg.(type) {
	case tea.WindowSizeMsg:
		if m.Width > 0 {
			a.width = m.Width
		}
		if m.Height > 0 {
			a.height = m.Height
		}
		return a, nil
	case runEventMsg:
		return a.handleRunEvent(m)
	case tea.KeyMsg:
		return a.handleKey(m)
	}
	return a, nil
}

func (a *App) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	if key == "ctrl+c" && (a.mode != ModeRun || !a.runActive) {
		return a, tea.Quit
	}
	switch a.mode {
	case ModeBrowse:
		return a.updateBrowse(key)
	case ModeFilter:
		return a.updateFilter(msg)
	case ModeEditor:
		return a.updateEditor(msg)
	case ModeParams:
		return a.updateParams(msg)
	case ModeRun:
		return a.updateRun(msg)
	case ModeVersions:
		return a.updateVersions(key)
	case ModeMenu:
		return a.updateMenu(key)
	case ModeMenuInput:
		return a.updateMenuInput(msg)
	case ModeConfirm:
		return a.updateConfirm(key)
	case ModeHelp:
		return a.updateHelp(key)
	}
	return a, nil
}

func (a *App) updateBrowse(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "q":
		return a, tea.Quit
	case "j", "down":
		a.moveBrowseCursor(1)
	case "k", "up":
		a.moveBrowseCursor(-1)
	case "/":
		a.mode = ModeFilter
	case "n":
		a.openEditorNew()
	case "m":
		a.menuCursor = 0
		a.statusSnapshot = ""
		a.mode = ModeMenu
	case "t":
		a.toggleTheme()
	case "R":
		if a.refreshRegistry() {
			a.setToast("Registry reloaded", false)
		}
	case "?":
		a.mode = ModeHelp
	default:
		return a.updateBrowseSelection(key)
	}
	return a, nil
}

func (a *App) moveBrowseCursor(delta int) {
	next := a.cursor + delta
	if next >= 0 && next < len(a.filtered) {
		a.cursor = next
		a.loadSelectedDetail()
	}
}

func (a *App) updateBrowseSelection(key string) (tea.Model, tea.Cmd) {
	if !a.hasDetail {
		return a, nil
	}
	switch key {
	case "e":
		a.openEditorEdit(a.detail)
	case "enter", "r":
		return a.initiateRun(a.detail)
	case "d":
		a.openConfirm(
			ConfirmDeleteSet,
			"Delete Command Set",
			fmt.Sprintf("Permanently delete %q and all of its versions?", a.detail.Name),
			a.detail.Name,
			0,
			ModeBrowse,
		)
	case "v":
		a.openVersions(a.detail.Name)
	}
	return a, nil
}

func (a *App) toggleTheme() {
	if a.theme.Name == ThemeAmber {
		a.theme = NewTheme(ThemeHighContrast)
		a.setToast("Theme switched to High Contrast", false)
	} else {
		a.theme = NewTheme(ThemeAmber)
		a.setToast("Theme switched to Carbon Amber", false)
	}
}

func (a *App) updateFilter(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		a.filterQuery = ""
		a.applyFilter()
		a.mode = ModeBrowse
	case "enter":
		a.mode = ModeBrowse
	case "backspace":
		if len(a.filterQuery) > 0 {
			runes := []rune(a.filterQuery)
			a.filterQuery = string(runes[:len(runes)-1])
			a.applyFilter()
		}
	default:
		if len(msg.Runes) > 0 {
			a.filterQuery += string(msg.Runes)
			a.applyFilter()
		}
	}
	return a, nil
}

func (a *App) openEditorNew() {
	a.editorIsNew = true
	a.editorOldName = ""
	a.editorFocus = 0
	a.editorName = ""
	a.editorDesc = ""
	a.editorTags = ""
	a.editorCmds = ""
	a.editorErr = ""
	a.mode = ModeEditor
}

func (a *App) openEditorEdit(cs adapters.CommandSetSummary) {
	a.editorIsNew = false
	a.editorOldName = cs.Name
	a.editorFocus = 0
	a.editorName = cs.Name
	a.editorDesc = cs.Description
	a.editorTags = strings.Join(cs.Tags, ", ")
	a.editorCmds = strings.Join(cs.Commands, "\n")
	a.editorErr = ""
	a.mode = ModeEditor
}

func (a *App) updateEditor(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		a.mode = ModeBrowse
		return a, nil
	case "tab", "down":
		a.editorFocus = (a.editorFocus + 1) % 4
		return a, nil
	case "shift+tab", "up":
		a.editorFocus = (a.editorFocus + 3) % 4
		return a, nil
	case "ctrl+s":
		a.saveEditor()
		return a, nil
	case "enter":
		if a.editorFocus == 3 {
			a.editorCmds += "\n"
		} else {
			a.editorFocus = (a.editorFocus + 1) % 4
		}
		return a, nil
	case "backspace":
		a.editFieldBackspace()
		return a, nil
	default:
		if len(msg.Runes) > 0 {
			a.editFieldAppend(string(msg.Runes))
		}
	}
	return a, nil
}

func (a *App) editFieldPtr() *string {
	switch a.editorFocus {
	case 0:
		return &a.editorName
	case 1:
		return &a.editorDesc
	case 2:
		return &a.editorTags
	default:
		return &a.editorCmds
	}
}

func (a *App) editFieldBackspace() {
	p := a.editFieldPtr()
	runes := []rune(*p)
	if len(runes) > 0 {
		*p = string(runes[:len(runes)-1])
	}
}

func (a *App) editFieldAppend(s string) {
	p := a.editFieldPtr()
	*p += s
}

func (a *App) saveEditor() {
	name := strings.TrimSpace(a.editorName)
	if name == "" {
		a.editorErr = "Name is required"
		return
	}
	rawCmds := SplitCommands(a.editorCmds)
	if len(rawCmds) == 0 {
		a.editorErr = "At least one command is required"
		return
	}
	cleanCmds := make([]string, 0, len(rawCmds))
	for _, c := range rawCmds {
		s := executor.Sanitize(c)
		if err := executor.ValidateCommand(s); err != nil {
			a.editorErr = err.Error()
			return
		}
		cleanCmds = append(cleanCmds, s)
	}

	cs := adapters.CommandSetSummary{
		Name:        name,
		Description: strings.TrimSpace(a.editorDesc),
		Tags:        ParseTags(a.editorTags),
		Commands:    cleanCmds,
	}
	ctx := context.Background()
	var err error
	if a.editorIsNew {
		err = a.uiModel.Save(ctx, cs)
		if err == nil && len(cs.Tags) > 0 {
			err = a.uiModel.UpdateCommandSet(ctx, cs.Name, cs)
		}
	} else {
		err = a.uiModel.UpdateCommandSetAndReplaceCommands(ctx, a.editorOldName, cs)
	}
	if err != nil {
		a.editorErr = err.Error()
		return
	}
	a.refreshRegistry()
	a.mode = ModeBrowse
	if a.editorIsNew {
		a.setToast(fmt.Sprintf("Created %q", cs.Name), false)
	} else {
		a.setToast(fmt.Sprintf("Updated %q", cs.Name), false)
	}
}

func (a *App) initiateRun(cs adapters.CommandSetSummary) (tea.Model, tea.Cmd) {
	params := ExtractParams(cs.Commands)
	if len(params) > 0 {
		a.paramNames = params
		a.paramValues = make([]string, len(params))
		a.paramFocus = 0
		a.paramCmds = cs.Commands
		a.paramTarget = cs.Name
		a.mode = ModeParams
		return a, nil
	}
	return a.startRun(cs.Name, cs.Commands)
}

func (a *App) updateParams(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		a.mode = ModeBrowse
		return a, nil
	case "tab", "down":
		a.paramFocus = (a.paramFocus + 1) % len(a.paramNames)
		return a, nil
	case "shift+tab", "up":
		a.paramFocus = (a.paramFocus + len(a.paramNames) - 1) % len(a.paramNames)
		return a, nil
	case "enter":
		if a.paramFocus < len(a.paramNames)-1 {
			a.paramFocus++
			return a, nil
		}
		vals := make(map[string]string, len(a.paramNames))
		for i, k := range a.paramNames {
			vals[k] = a.paramValues[i]
		}
		resolved := SubstituteParams(a.paramCmds, vals)
		return a.startRun(a.paramTarget, resolved)
	case "backspace":
		r := []rune(a.paramValues[a.paramFocus])
		if len(r) > 0 {
			a.paramValues[a.paramFocus] = string(r[:len(r)-1])
		}
	default:
		if len(msg.Runes) > 0 {
			a.paramValues[a.paramFocus] += string(msg.Runes)
		}
	}
	return a, nil
}

func waitNextRunEvent(runID int, h adapters.RunHandle) tea.Cmd {
	return func() tea.Msg {
		ev, ok := <-h.Events()
		return runEventMsg{runID: runID, ev: ev, closed: !ok}
	}
}

func (a *App) startRun(name string, cmds []string) (tea.Model, tea.Cmd) {
	h, err := a.uiModel.RunCommands(context.Background(), name, cmds)
	if err != nil {
		a.setToast(fmt.Sprintf("Run failed: %v", err), true)
		a.mode = ModeBrowse
		return a, nil
	}
	a.runName = name
	a.runHandle = h
	a.runLines = nil
	a.runActive = true
	a.runErr = ""
	a.runInput = ""
	a.runID++
	a.runScroll = 0
	a.mode = ModeRun
	return a, waitNextRunEvent(a.runID, h)
}

func (a *App) handleRunEvent(m runEventMsg) (tea.Model, tea.Cmd) {
	if m.runID != a.runID {
		return a, nil
	}
	if m.closed {
		a.runActive = false
		a.runHandle = nil
		a.runScroll = maxInt(0, len(a.runLines)-a.runMaxOut())
		return a, nil
	}
	if m.ev.Err != nil {
		a.runErr = m.ev.Err.Error()
		a.runLines = append(a.runLines, fmt.Sprintf("[error] %v", m.ev.Err))
	} else {
		a.runLines = append(a.runLines, m.ev.Line)
	}
	if a.runHandle != nil {
		return a, waitNextRunEvent(a.runID, a.runHandle)
	}
	return a, nil
}

func (a *App) runMaxOut() int {
	toastH := 0
	if a.toast != "" {
		toastH = 1
	}
	bodyH := maxInt(1, a.height-2-toastH)
	return maxInt(2, bodyH-8)
}

func (a *App) updateRun(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	if !a.runActive {
		switch key {
		case "esc", "q", "enter":
			a.mode = ModeBrowse
		case "up", "k":
			if a.runScroll > 0 {
				a.runScroll--
			}
		case "down", "j":
			if a.runScroll < maxInt(0, len(a.runLines)-a.runMaxOut()) {
				a.runScroll++
			}
		}
		return a, nil
	}
	switch key {
	case "ctrl+c":
		if a.runHandle != nil {
			a.runHandle.Cancel()
			a.runHandle = nil
		}
		a.runID++
		a.runActive = false
		a.runErr = "canceled by user"
		return a, nil
	case "enter":
		line := a.runInput + "\n"
		a.runInput = ""
		if h := a.runHandle; h != nil {
			return a, func() tea.Msg {
				_, _ = h.WriteInput([]byte(line))
				return nil
			}
		}
	case "backspace":
		r := []rune(a.runInput)
		if len(r) > 0 {
			a.runInput = string(r[:len(r)-1])
		}
	default:
		if len(msg.Runes) > 0 {
			a.runInput += string(msg.Runes)
		}
	}
	return a, nil
}

func (a *App) openVersions(name string) {
	vers, err := a.uiModel.ListVersions(context.Background(), name)
	if err != nil {
		a.setToast(fmt.Sprintf("History error: %v", err), true)
		return
	}
	a.versions = vers
	a.versionCursor = 0
	a.mode = ModeVersions
}

func (a *App) updateVersions(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc", "q":
		a.mode = ModeBrowse
	case "j", "down":
		if a.versionCursor < len(a.versions)-1 {
			a.versionCursor++
		}
	case "k", "up":
		if a.versionCursor > 0 {
			a.versionCursor--
		}
	case "r", "enter":
		if len(a.versions) > 0 {
			v := a.versions[a.versionCursor]
			a.openConfirm(
				ConfirmRollbackVersion,
				"Rollback Version",
				fmt.Sprintf("Roll back %q to v%d?", a.detail.Name, v.Version),
				a.detail.Name,
				v.Version,
				ModeVersions,
			)
		}
	case "d":
		if len(a.versions) > 0 {
			v := a.versions[a.versionCursor]
			a.openConfirm(
				ConfirmDeleteVersion,
				"Delete Version",
				fmt.Sprintf("Delete version v%d of %q permanently?", v.Version, a.detail.Name),
				a.detail.Name,
				v.Version,
				ModeVersions,
			)
		}
	}
	return a, nil
}

func (a *App) updateMenu(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc", "q":
		a.mode = ModeBrowse
	case "j", "down":
		a.menuCursor = (a.menuCursor + 1) % len(menuEntries)
	case "k", "up":
		a.menuCursor = (a.menuCursor + len(menuEntries) - 1) % len(menuEntries)
	case "enter":
		return a.activateMenu(menuEntries[a.menuCursor].Action)
	}
	return a, nil
}

func (a *App) activateMenu(action MenuAction) (tea.Model, tea.Cmd) {
	a.menuAction = action
	switch action {
	case MenuExportSet:
		if !a.hasDetail {
			a.setToast("Select a command set first", true)
			a.mode = ModeBrowse
			return a, nil
		}
		a.menuPrompt = fmt.Sprintf("Export path for %q", a.detail.Name)
		a.menuInput = a.detail.Name + ".db"
		a.mode = ModeMenuInput
	case MenuExportDB:
		a.menuPrompt = "Destination path for full database export"
		a.menuInput = "krnr-backup.db"
		a.mode = ModeMenuInput
	case MenuImportSet:
		a.menuPrompt = "Source .db path to import command set"
		a.menuInput = ""
		a.menuPolicyIdx = 0
		a.mode = ModeMenuInput
	case MenuImportDB:
		a.menuPrompt = "Source .db path to import full database"
		a.menuInput = ""
		a.mode = ModeMenuInput
	case MenuStatus:
		st, err := getInstallStatus()
		if err != nil {
			a.statusSnapshot = fmt.Sprintf("Status error: %v", err)
		} else {
			a.statusSnapshot = fmt.Sprintf("User: %s (installed=%v, PATH=%v) | System: %s (installed=%v)",
				st.UserPath, st.UserInstalled, st.UserOnPath, st.SystemPath, st.SystemInstalled)
		}
	case MenuInstall:
		actions, err := a.uiModel.Install(context.Background(), install.Options{})
		if err != nil {
			a.setToast(fmt.Sprintf("Install failed: %v", err), true)
		} else {
			a.setToast(strings.Join(actions, "; "), false)
		}
		a.mode = ModeBrowse
	case MenuUninstall:
		a.openConfirm(
			ConfirmUninstall,
			"Uninstall krnr",
			"Remove the installed krnr binary and PATH entry?",
			"",
			0,
			ModeMenu,
		)
	case MenuToggleTheme:
		a.toggleTheme()
		a.mode = ModeBrowse
	case MenuReload:
		if a.refreshRegistry() {
			a.setToast("Registry reloaded", false)
		}
		a.mode = ModeBrowse
	}
	return a, nil
}

func (a *App) updateMenuInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		a.mode = ModeMenu
		return a, nil
	case "tab":
		if a.menuAction == MenuImportSet {
			a.menuPolicyIdx = (a.menuPolicyIdx + 1) % len(importPolicies)
		}
		return a, nil
	case "enter":
		path := strings.TrimSpace(a.menuInput)
		if path == "" {
			a.setToast("Path cannot be empty", true)
			return a, nil
		}
		return a.executeMenuInput(path)
	case "backspace":
		r := []rune(a.menuInput)
		if len(r) > 0 {
			a.menuInput = string(r[:len(r)-1])
		}
	default:
		if len(msg.Runes) > 0 {
			a.menuInput += string(msg.Runes)
		}
	}
	return a, nil
}

func (a *App) executeMenuInput(path string) (tea.Model, tea.Cmd) {
	ctx := context.Background()
	switch a.menuAction {
	case MenuExportSet:
		if err := a.uiModel.Export(ctx, a.detail.Name, path); err != nil {
			a.setToast(fmt.Sprintf("Export failed: %v", err), true)
		} else {
			a.setToast(fmt.Sprintf("Exported %q to %s", a.detail.Name, path), false)
		}
		a.mode = ModeBrowse
	case MenuExportDB:
		if err := a.uiModel.Export(ctx, "", path); err != nil {
			a.setToast(fmt.Sprintf("Export DB failed: %v", err), true)
		} else {
			a.setToast(fmt.Sprintf("Exported database to %s", path), false)
		}
		a.mode = ModeBrowse
	case MenuImportSet:
		policy := importPolicies[a.menuPolicyIdx]
		if err := a.uiModel.ImportSet(ctx, path, policy, true); err != nil {
			a.setToast(fmt.Sprintf("Import set failed: %v", err), true)
		} else {
			a.refreshRegistry()
			a.setToast(fmt.Sprintf("Imported command set from %s (%s)", path, policy), false)
		}
		a.mode = ModeBrowse
	case MenuImportDB:
		a.openConfirm(
			ConfirmImportDBOverwrite,
			"Overwrite Local Database",
			fmt.Sprintf("Replace active krnr database with %q?", path),
			path,
			0,
			ModeMenu,
		)
	}
	return a, nil
}

func (a *App) openConfirm(kind ConfirmKind, title, message, target string, ver int, ret ScreenMode) {
	a.confirmKind = kind
	a.confirmTitle = title
	a.confirmMessage = message
	a.confirmTarget = target
	a.confirmVersion = ver
	a.confirmReturn = ret
	a.mode = ModeConfirm
}

func (a *App) updateConfirm(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "n", "N", "esc":
		a.confirmKind = ConfirmNone
		a.mode = a.confirmReturn
		a.setToast("Action canceled", false)
	case "y", "Y", "enter":
		a.executeConfirmed()
	}
	return a, nil
}

func (a *App) executeConfirmed() {
	ctx := context.Background()
	kind := a.confirmKind
	a.confirmKind = ConfirmNone

	switch kind {
	case ConfirmDeleteSet:
		if err := a.uiModel.Delete(ctx, a.confirmTarget); err != nil {
			a.setToast(fmt.Sprintf("Delete failed: %v", err), true)
		} else {
			a.refreshRegistry()
			a.setToast(fmt.Sprintf("Deleted %q", a.confirmTarget), false)
		}
		a.mode = ModeBrowse
	case ConfirmRollbackVersion:
		if err := a.uiModel.ApplyVersion(ctx, a.confirmTarget, a.confirmVersion); err != nil {
			a.setToast(fmt.Sprintf("Rollback failed: %v", err), true)
		} else {
			a.refreshRegistry()
			a.setToast(fmt.Sprintf("Rolled back %q to v%d", a.confirmTarget, a.confirmVersion), false)
		}
		a.mode = ModeBrowse
	case ConfirmDeleteVersion:
		if err := a.uiModel.DeleteVersion(ctx, a.confirmTarget, a.confirmVersion); err != nil {
			a.setToast(fmt.Sprintf("Delete version failed: %v", err), true)
		} else {
			a.setToast(fmt.Sprintf("Deleted v%d of %q", a.confirmVersion, a.confirmTarget), false)
		}
		a.mode = ModeBrowse
		a.openVersions(a.confirmTarget)
	case ConfirmImportDBOverwrite:
		if err := a.uiModel.ImportDB(ctx, a.confirmTarget, true); err != nil {
			a.setToast(fmt.Sprintf("Import DB failed: %v", err), true)
		} else if err := a.uiModel.ReopenDB(ctx); err != nil {
			a.setToast(fmt.Sprintf("Imported DB, reopen failed: %v", err), true)
		} else {
			a.syncFromCache()
			a.setToast(fmt.Sprintf("Database imported from %s", a.confirmTarget), false)
		}
		a.mode = ModeBrowse
	case ConfirmUninstall:
		actions, err := a.uiModel.Uninstall(ctx)
		if err != nil {
			a.setToast(fmt.Sprintf("Uninstall failed: %v", err), true)
		} else {
			a.setToast(strings.Join(actions, "; "), false)
		}
		a.mode = ModeBrowse
	}
}

func (a *App) updateHelp(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc", "q", "?", "enter":
		a.mode = ModeBrowse
	}
	return a, nil
}
