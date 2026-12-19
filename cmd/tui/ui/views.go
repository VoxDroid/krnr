package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/VoxDroid/krnr/internal/version"
)

// View implements tea.Model and renders the active ScreenMode.
func (a *App) View() string {
	var body string
	switch a.mode {
	case ModeBrowse, ModeFilter:
		body = a.renderBrowse()
	case ModeEditor:
		body = a.renderEditor()
	case ModeParams:
		body = a.renderParams()
	case ModeRun:
		body = a.renderRun()
	case ModeVersions:
		body = a.renderVersions()
	case ModeMenu:
		body = a.renderMenu()
	case ModeMenuInput:
		body = a.renderMenuInput()
	case ModeConfirm:
		body = a.renderConfirm()
	case ModeHelp:
		body = a.renderHelp()
	}

	parts := []string{a.renderHeader()}
	if a.toast != "" {
		st := a.theme.StatusOK
		prefix := "[OK] "
		if a.toastIsErr {
			st = a.theme.StatusErr
			prefix = "[ERR] "
		}
		parts = append(parts, st.Render(prefix+a.toast))
	}
	parts = append(parts, body, a.renderFooter())
	return strings.Join(parts, "\n")
}

func (a *App) renderHeader() string {
	badge := a.theme.HeaderBadge.Render(" KRNR ")
	title := a.theme.Header.Render(fmt.Sprintf(" %s  |  %d sets  |  theme:%s ", version.Version, len(a.filtered), a.theme.Name))
	return lipgloss.JoinHorizontal(lipgloss.Top, badge, title)
}

func (a *App) renderBrowse() string {
	leftW := maxInt(26, a.width/3)
	rightW := maxInt(36, a.width-leftW-6)

	var listLines []string
	listLines = append(listLines, a.theme.PaneTitle.Render("COMMAND SETS"))
	if a.mode == ModeFilter {
		listLines = append(listLines, a.theme.InputActive.Render("/ "+a.filterQuery+"_"))
	} else if a.filterQuery != "" {
		listLines = append(listLines, a.theme.Muted.Render("filter: "+a.filterQuery))
	}
	if len(a.filtered) == 0 {
		listLines = append(listLines, a.theme.Muted.Render("No command sets found. Press 'n' to create one."))
	} else {
		for i, cs := range a.filtered {
			prefix := "  "
			style := a.theme.Item
			if i == a.cursor {
				prefix = "> "
				style = a.theme.ItemSelected
			}
			line := prefix + cs.Name
			if len(cs.Tags) > 0 {
				line += "  #" + strings.Join(cs.Tags, " #")
			}
			listLines = append(listLines, style.Render(line))
		}
	}
	leftPane := a.theme.PaneActive.Width(leftW).Render(strings.Join(listLines, "\n"))

	var detailLines []string
	detailLines = append(detailLines, a.theme.PaneTitle.Render("INSPECTOR"))
	if !a.hasDetail {
		detailLines = append(detailLines, a.theme.Muted.Render("Select a command set to inspect its pipeline."))
	} else {
		d := a.detail
		detailLines = append(detailLines, a.theme.Label.Render("Name: ")+a.theme.Value.Render(d.Name))
		if d.Description != "" {
			detailLines = append(detailLines, a.theme.Label.Render("Desc: ")+a.theme.Value.Render(d.Description))
		}
		if len(d.Tags) > 0 {
			detailLines = append(detailLines, a.theme.Label.Render("Tags: ")+a.theme.Tag.Render("#"+strings.Join(d.Tags, " #")))
		}
		if d.AuthorName != "" {
			detailLines = append(detailLines, a.theme.Label.Render("Author: ")+a.theme.Muted.Render(d.AuthorName))
		}
		params := ExtractParams(d.Commands)
		if len(params) > 0 {
			detailLines = append(detailLines, a.theme.Label.Render("Params: ")+a.theme.StatusWarn.Render(strings.Join(params, ", ")))
		}
		detailLines = append(detailLines, "", a.theme.Label.Render("Commands:"))
		for i, c := range d.Commands {
			detailLines = append(detailLines, a.theme.Code.Render(fmt.Sprintf("%d. %s", i+1, c)))
		}
	}
	rightPane := a.theme.Pane.Width(rightW).Render(strings.Join(detailLines, "\n"))
	return lipgloss.JoinHorizontal(lipgloss.Top, leftPane, " ", rightPane)
}

func (a *App) renderEditor() string {
	title := "EDIT COMMAND SET"
	if a.editorIsNew {
		title = "NEW COMMAND SET"
	}
	fields := []struct {
		label string
		val   string
	}{
		{"Name", a.editorName},
		{"Description", a.editorDesc},
		{"Tags (comma-separated)", a.editorTags},
		{"Commands (one per line)", a.editorCmds},
	}
	lines := []string{a.theme.ModalTitle.Render(title), ""}
	for i, f := range fields {
		st := a.theme.Input
		cursor := ""
		if i == a.editorFocus {
			st = a.theme.InputActive
			cursor = "_"
		}
		lines = append(lines, a.theme.Label.Render(f.label), st.Render(f.val+cursor))
	}
	if a.editorErr != "" {
		lines = append(lines, "", a.theme.StatusErr.Render("Validation: "+a.editorErr))
	}
	lines = append(lines, "", a.theme.Muted.Render("Tab: next field  |  Ctrl+S: save  |  Esc: cancel"))
	return a.theme.Modal.Render(strings.Join(lines, "\n"))
}

func (a *App) renderParams() string {
	lines := []string{
		a.theme.ModalTitle.Render(fmt.Sprintf("PARAMETERS FOR %s", strings.ToUpper(a.paramTarget))),
		a.theme.Muted.Render("Enter values (or env:VAR) and press Enter on the last field to run."),
		"",
	}
	for i, name := range a.paramNames {
		st := a.theme.Input
		cursor := ""
		if i == a.paramFocus {
			st = a.theme.InputActive
			cursor = "_"
		}
		lines = append(lines, a.theme.Label.Render("{{"+name+"}}"), st.Render(a.paramValues[i]+cursor))
	}
	return a.theme.Modal.Render(strings.Join(lines, "\n"))
}

func (a *App) renderRun() string {
	state := a.theme.StatusOK.Render("FINISHED")
	if a.runActive {
		state = a.theme.StatusWarn.Render("RUNNING")
	} else if a.runErr != "" {
		state = a.theme.StatusErr.Render("ERROR: " + a.runErr)
	}
	lines := []string{
		a.theme.ModalTitle.Render(fmt.Sprintf("EXECUTION CONSOLE: %s", a.runName)) + "  " + state,
		"",
	}
	start := a.runScroll
	if start >= len(a.runLines) {
		start = 0
	}
	for _, l := range a.runLines[start:] {
		lines = append(lines, a.theme.Value.Render(l))
	}
	if a.runActive {
		lines = append(lines, "", a.theme.InputActive.Render("stdin> "+a.runInput+"_"))
		lines = append(lines, a.theme.Muted.Render("Enter: send stdin  |  Ctrl+C: cancel run"))
	} else {
		lines = append(lines, "", a.theme.Muted.Render("j/k: scroll  |  Esc/Enter/q: return to workbench"))
	}
	return a.theme.Modal.Render(strings.Join(lines, "\n"))
}

func (a *App) renderVersions() string {
	lines := []string{a.theme.ModalTitle.Render(fmt.Sprintf("VERSION HISTORY: %s", a.detail.Name)), ""}
	if len(a.versions) == 0 {
		lines = append(lines, a.theme.Muted.Render("No recorded versions."))
	} else {
		for i, v := range a.versions {
			prefix := "  "
			st := a.theme.Item
			if i == a.versionCursor {
				prefix = "> "
				st = a.theme.ItemSelected
			}
			lines = append(lines, st.Render(fmt.Sprintf("%sv%d  [%s]  %s  (%d cmds)", prefix, v.Version, v.Operation, v.CreatedAt, len(v.Commands))))
		}
	}
	lines = append(lines, "", a.theme.Muted.Render("r/Enter: rollback (confirm)  |  d: delete version (confirm)  |  Esc: back"))
	return a.theme.Modal.Render(strings.Join(lines, "\n"))
}

func (a *App) renderMenu() string {
	lines := []string{a.theme.ModalTitle.Render("ACTIONS PALETTE"), ""}
	for i, e := range menuEntries {
		prefix := "  "
		st := a.theme.Item
		if i == a.menuCursor {
			prefix = "> "
			st = a.theme.ItemSelected
		}
		lines = append(lines, st.Render(prefix+e.Label)+"  "+a.theme.Muted.Render(e.Hint))
	}
	if a.statusSnapshot != "" {
		lines = append(lines, "", a.theme.Code.Render(a.statusSnapshot))
	}
	lines = append(lines, "", a.theme.Muted.Render("Enter: run action  |  Esc: close"))
	return a.theme.Modal.Render(strings.Join(lines, "\n"))
}

func (a *App) renderMenuInput() string {
	lines := []string{
		a.theme.ModalTitle.Render(a.menuPrompt),
		"",
		a.theme.InputActive.Render(a.menuInput + "_"),
	}
	if a.menuAction == MenuImportSet {
		lines = append(lines, "", a.theme.Label.Render("Conflict Policy (Tab to cycle): ")+a.theme.StatusWarn.Render(importPolicies[a.menuPolicyIdx]))
	}
	lines = append(lines, "", a.theme.Muted.Render("Enter: submit  |  Esc: back"))
	return a.theme.Modal.Render(strings.Join(lines, "\n"))
}

func (a *App) renderConfirm() string {
	lines := []string{
		a.theme.StatusWarn.Render("CONFIRM: " + a.confirmTitle),
		"",
		a.theme.Value.Render(a.confirmMessage),
		"",
		a.theme.KeyHint.Render("[y / Enter]") + a.theme.Muted.Render(" Confirm   ") + a.theme.KeyHint.Render("[n / Esc]") + a.theme.Muted.Render(" Cancel"),
	}
	return a.theme.Modal.Render(strings.Join(lines, "\n"))
}

func (a *App) renderHelp() string {
	lines := []string{
		a.theme.ModalTitle.Render("KRNR WORKBENCH KEYBOARD SHORTCUTS"),
		"",
		"j/k or Up/Down   Move selection",
		"Enter or r       Run selected command set (prompts for {{params}})",
		"/                Filter by name, description, or #tag",
		"n / e            Create new or edit selected command set",
		"d                Delete selected command set (with confirmation)",
		"v                Inspect version history & rollback",
		"m                Open Actions palette (export, import, status, install)",
		"t                Toggle Carbon Amber / High Contrast theme",
		"R                Reload SQLite registry",
		"?                Toggle this help overlay",
		"q / Ctrl+C       Quit",
		"",
		a.theme.Muted.Render("Press Esc or ? to return."),
	}
	return a.theme.Modal.Render(strings.Join(lines, "\n"))
}

func (a *App) renderFooter() string {
	hints := "j/k move  |  Enter run  |  / filter  |  n new  |  e edit  |  d delete  |  v versions  |  m actions  |  t theme  |  ? help  |  q quit"
	return a.theme.Footer.Render(hints)
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
