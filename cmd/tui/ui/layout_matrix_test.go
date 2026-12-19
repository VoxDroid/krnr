package ui

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/VoxDroid/krnr/internal/tui/adapters"
	modelpkg "github.com/VoxDroid/krnr/internal/tui/model"
)

func buildRichApp() *App {
	sets := make([]adapters.CommandSetSummary, 0, 20)
	for i := 1; i <= 20; i++ {
		cmds := make([]string, 0, 18)
		for j := 1; j <= 18; j++ {
			cmds = append(cmds, fmt.Sprintf("echo step-%d-with-long-parameter-{{env}}-{{tag}}-output-%d", i, j))
		}
		sets = append(sets, adapters.CommandSetSummary{
			Name:        fmt.Sprintf("service-pipeline-workflow-%02d", i),
			Description: "Long operational description for testing responsive wrapping and truncation cleanly",
			AuthorName:  "VoxDroid",
			AuthorEmail: "vox@example.com",
			Tags:        []string{"ops", "prod", "deploy"},
			Commands:    cmds,
		})
	}
	reg := &fakeReg{
		sets: sets,
		versions: []adapters.Version{
			{Version: 1, Description: "initial"},
			{Version: 2, Description: "added staging"},
		},
	}
	m := modelpkg.New(reg, &fakeExec{}, &fakeIE{}, &fakeInst{})
	app := NewModel(m)
	app.cursor = 10
	app.loadSelectedDetail()
	app.setToast("Operation completed with a long status message that must never wrap or clip badly", false)
	return app
}

func TestResponsiveLayoutMatrixAllModes(t *testing.T) {
	sizes := []struct{ w, h int }{
		{60, 20},
		{80, 24},
		{100, 30},
		{120, 36},
		{160, 45},
	}
	modes := []ScreenMode{
		ModeBrowse, ModeFilter, ModeEditor, ModeParams, ModeRun,
		ModeVersions, ModeMenu, ModeMenuInput, ModeConfirm, ModeHelp,
	}

	app := buildRichApp()
	app.runName = "service-pipeline-workflow-11"
	app.runActive = true
	for i := 0; i < 40; i++ {
		app.runLines = append(app.runLines, fmt.Sprintf("line %02d: streaming output payload that may exceed narrow terminal widths", i))
	}
	app.paramNames = []string{"env", "tag"}
	app.paramValues = []string{"prod", "v2.0.0"}
	app.menuPrompt = "Output .db file path"
	app.menuInput = "/very/long/path/to/exported/backup/directory/service-pipeline-workflow-11.db"
	app.confirmTitle = "Delete Command Set"
	app.confirmMessage = "Permanently delete service-pipeline-workflow-11?"

	for _, sz := range sizes {
		app.Update(tea.WindowSizeMsg{Width: sz.w, Height: sz.h})
		for _, mode := range modes {
			app.mode = mode
			view := app.View()
			lines := strings.Split(view, "\n")
			if len(lines) > sz.h {
				t.Errorf("size %dx%d mode %d: height %d exceeds %d", sz.w, sz.h, mode, len(lines), sz.h)
			}
			for idx, line := range lines {
				if lw := lipgloss.Width(line); lw > sz.w {
					t.Errorf("size %dx%d mode %d line %d: width %d exceeds %d (%q)", sz.w, sz.h, mode, idx, lw, sz.w, line)
				}
			}
		}
	}
}

func TestViewsAndBrowseEdgeHelpers(t *testing.T) {
	if s, e := windowBounds(0, 20, 5); s != 0 || e != 5 {
		t.Fatalf("windowBounds start clamp: %d %d", s, e)
	}
	if s, e := windowBounds(19, 20, 5); s != 15 || e != 20 {
		t.Fatalf("windowBounds end clamp: %d %d", s, e)
	}
	if got := truncateRunes("abcdef", 0); got != "" {
		t.Fatalf("truncateRunes 0: %q", got)
	}
	if got := truncateRunes("abcdef", 3); got != "abc" {
		t.Fatalf("truncateRunes 3: %q", got)
	}
	if got := tailRunes("abcdef", 3); got != "def" {
		t.Fatalf("tailRunes 3: %q", got)
	}
	if got := clampInt(1, 5, 10); got != 5 {
		t.Fatalf("clampInt lo: %d", got)
	}
	if got := clampInt(20, 5, 10); got != 10 {
		t.Fatalf("clampInt hi: %d", got)
	}
	if got := minInt(10, 3); got != 3 {
		t.Fatalf("minInt: %d", got)
	}
	if got := joinFittingHints([]string{"very-long-hint-item"}, " | ", 5); got != "ve..." {
		t.Fatalf("joinFittingHints narrow: %q", got)
	}

	compactApp := buildRichApp()
	compactApp.Update(tea.WindowSizeMsg{Width: 80, Height: 12})
	compactApp.detail.Commands = []string{"c1", "c2", "c3", "c4", "c5", "c6", "c7", "c8", "c9", "c10"}
	compactApp.hasDetail = true
	_ = compactApp.renderDetailContent(40, 6)
	compactApp.mode = ModeBrowse
	_ = compactApp.View()
	compactApp.mode = ModeHelp
	_ = compactApp.View()

	app := NewModel(nil)
	app.hasDetail = false
	app.updateBrowseSelection("e")
	app.mode = ScreenMode(99)
	if body := app.renderBody(10); body != "" {
		t.Fatalf("expected empty body for unknown mode, got %q", body)
	}
}
