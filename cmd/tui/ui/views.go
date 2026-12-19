package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/VoxDroid/krnr/internal/version"
)

// View implements tea.Model and renders the active ScreenMode bounded to
// the current terminal width and height so no line overflows or clips.
func (a *App) View() string {
	header := a.renderHeader()
	footer := a.renderFooter()
	parts := []string{header}
	toastH := 0
	if a.toast != "" {
		parts = append(parts, a.renderToast())
		toastH = 1
	}
	bodyH := maxInt(1, a.height-2-toastH)
	body := a.renderBody(bodyH)
	if a.mode != ModeBrowse && a.mode != ModeFilter {
		body = lipgloss.Place(a.width, bodyH, lipgloss.Center, lipgloss.Center, body)
	}
	parts = append(parts, body, footer)
	return strings.Join(parts, "\n")
}

func (a *App) renderBody(bodyH int) string {
	switch a.mode {
	case ModeBrowse, ModeFilter:
		return a.renderBrowse(bodyH)
	case ModeEditor:
		return a.renderEditor(bodyH)
	case ModeParams:
		return a.renderParams(bodyH)
	case ModeRun:
		return a.renderRun(bodyH)
	case ModeVersions:
		return a.renderVersions(bodyH)
	case ModeMenu:
		return a.renderMenu(bodyH)
	case ModeMenuInput:
		return a.renderMenuInput()
	case ModeConfirm:
		return a.renderConfirm()
	case ModeHelp:
		return a.renderHelp(bodyH)
	default:
		return ""
	}
}

func (a *App) renderHeader() string {
	badge := a.theme.HeaderBadge.Render(" KRNR ")
	badgeW := lipgloss.Width(badge)
	rem := maxInt(10, a.width-badgeW)
	info := fmt.Sprintf(" %s | %d sets | theme:%s ", version.Version, len(a.filtered), a.theme.Name)
	title := a.theme.Header.Width(rem).MaxWidth(rem).Render(truncateRunes(info, maxInt(4, rem-2)))
	return lipgloss.JoinHorizontal(lipgloss.Top, badge, title)
}

func (a *App) renderToast() string {
	st := a.theme.StatusOK
	prefix := "[OK] "
	if a.toastIsErr {
		st = a.theme.StatusErr
		prefix = "[ERR] "
	}
	return st.MaxWidth(a.width).Render(truncateRunes(prefix+a.toast, a.width))
}

func (a *App) browsePaneWidths() (int, int) {
	// RoundedBorder adds +2 cols per pane (+4 total) and separator adds +1 => +5.
	avail := maxInt(28, a.width-5)
	leftW := clampInt(avail/3, 18, avail-16)
	rightW := maxInt(16, avail-leftW)
	return leftW, rightW
}

func (a *App) renderBrowse(bodyH int) string {
	leftW, rightW := a.browsePaneWidths()
	innerH := maxInt(4, bodyH-2)
	leftPane := a.theme.PaneActive.Width(leftW).Height(innerH).MaxHeight(bodyH).Render(a.renderListContent(leftW-2, innerH))
	rightPane := a.theme.Pane.Width(rightW).Height(innerH).MaxHeight(bodyH).Render(a.renderDetailContent(rightW-2, innerH))
	return lipgloss.JoinHorizontal(lipgloss.Top, leftPane, " ", rightPane)
}

func (a *App) renderListContent(innerW, innerH int) string {
	lines := []string{a.theme.PaneTitle.Render(truncateRunes("COMMAND SETS", innerW))}
	if a.mode == ModeFilter {
		q := tailRunes("/ "+a.filterQuery+"_", maxInt(6, innerW))
		lines = append(lines, a.theme.StatusWarn.Render(q))
	} else if a.filterQuery != "" {
		lines = append(lines, a.theme.Muted.Render(truncateRunes("filter: "+a.filterQuery, innerW)))
	}
	if len(a.filtered) == 0 {
		msg := "No sets. Press 'n' to create."
		if a.filterQuery != "" {
			msg = "No sets match filter."
		}
		lines = append(lines, a.theme.Muted.Render(truncateRunes(msg, innerW)))
		return strings.Join(lines, "\n")
	}
	maxRows := maxInt(1, innerH-len(lines))
	start, end := windowBounds(a.cursor, len(a.filtered), maxRows)
	for i := start; i < end; i++ {
		cs := a.filtered[i]
		prefix := "  "
		st := a.theme.Item
		if i == a.cursor {
			prefix = "> "
			st = a.theme.ItemSelected.Width(innerW)
		}
		text := prefix + cs.Name
		if len(cs.Tags) > 0 {
			text += " #" + strings.Join(cs.Tags, " #")
		}
		lines = append(lines, st.Render(truncateRunes(text, innerW)))
	}
	return strings.Join(lines, "\n")
}

func (a *App) renderDetailContent(innerW, innerH int) string {
	lines := []string{a.theme.PaneTitle.Render(truncateRunes("INSPECTOR", innerW))}
	if !a.hasDetail {
		lines = append(lines, a.theme.Muted.Render(truncateRunes("Select a command set to inspect.", innerW)))
		return strings.Join(lines, "\n")
	}
	d := a.detail
	lines = append(lines, a.theme.Label.Render("Name: ")+a.theme.Value.Render(truncateRunes(d.Name, maxInt(4, innerW-6))))
	if d.Description != "" {
		lines = append(lines, a.theme.Label.Render("Desc: ")+a.theme.Value.Render(truncateRunes(d.Description, maxInt(4, innerW-6))))
	}
	if len(d.Tags) > 0 {
		lines = append(lines, a.theme.Label.Render("Tags: ")+a.theme.Tag.Render(truncateRunes("#"+strings.Join(d.Tags, " #"), maxInt(4, innerW-6))))
	}
	if d.AuthorName != "" {
		lines = append(lines, a.theme.Label.Render("Author: ")+a.theme.Muted.Render(truncateRunes(d.AuthorName, maxInt(4, innerW-8))))
	}
	if params := ExtractParams(d.Commands); len(params) > 0 {
		lines = append(lines, a.theme.Label.Render("Params: ")+a.theme.StatusWarn.Render(truncateRunes(strings.Join(params, ", "), maxInt(4, innerW-8))))
	}
	lines = append(lines, a.theme.Label.Render("Commands:"))
	rem := innerH - len(lines)
	for i, c := range d.Commands {
		if i >= rem {
			break
		}
		cmdLine := truncateRunes(fmt.Sprintf("%d. %s", i+1, c), maxInt(6, innerW-2))
		lines = append(lines, a.theme.Code.Render(cmdLine))
	}
	return strings.Join(lines, "\n")
}

func (a *App) modalFrame(targetW int, content string) string {
	// Modal has RoundedBorder (+2w) and Padding(1, 2) inside Width.
	w := clampInt(targetW, 24, maxInt(24, a.width-2))
	return a.theme.Modal.Width(w).MaxWidth(a.width).Render(content)
}

func (a *App) renderEditor(bodyH int) string {
	title := "EDIT COMMAND SET"
	if a.editorIsNew {
		title = "NEW COMMAND SET"
	}
	innerW := clampInt(72, 20, maxInt(20, a.width-8))
	fields := []struct {
		label string
		val   string
	}{
		{"Name", a.editorName},
		{"Description", a.editorDesc},
		{"Tags (comma-separated)", a.editorTags},
		{"Commands (one per line)", a.editorCmds},
	}
	lines := []string{a.theme.ModalTitle.Render(truncateRunes(title, innerW))}
	compact := bodyH < 24
	for i, f := range fields {
		st := a.theme.Input
		cursor := ""
		if i == a.editorFocus {
			st = a.theme.InputActive
			cursor = "_"
		}
		val := strings.ReplaceAll(f.val, "\n", " ; ")
		if compact {
			rowW := maxInt(4, innerW-2)
			if i == a.editorFocus {
				lines = append(lines, a.theme.StatusWarn.Render("> "+tailRunes(f.label+": "+val+cursor, rowW)))
			} else {
				lines = append(lines, a.theme.Value.Render("  "+truncateRunes(f.label+": "+val, rowW)))
			}
		} else {
			boxW := maxInt(12, innerW-2)
			shown := truncateRunes(val, boxW-2)
			if i == a.editorFocus {
				shown = tailRunes(val+cursor, boxW-2)
			}
			lines = append(lines, a.theme.Label.Render(f.label), st.Width(boxW).Render(shown))
		}
	}
	if a.editorErr != "" {
		lines = append(lines, a.theme.StatusErr.Render(truncateRunes("Validation: "+a.editorErr, innerW)))
	}
	lines = append(lines, a.theme.Muted.Render(truncateRunes("Tab: next | Ctrl+S: save | Esc: cancel", innerW)))
	return a.modalFrame(innerW+4, strings.Join(lines, "\n"))
}

func (a *App) renderParams(bodyH int) string {
	innerW := clampInt(70, 20, maxInt(20, a.width-8))
	lines := []string{
		a.theme.ModalTitle.Render(truncateRunes("PARAMETERS: "+strings.ToUpper(a.paramTarget), innerW)),
		a.theme.Muted.Render(truncateRunes("Enter values (or env:VAR), Enter on last to run.", innerW)),
	}
	maxItems := maxInt(1, (bodyH-8)/2)
	start, end := windowBounds(a.paramFocus, len(a.paramNames), maxItems)
	for i := start; i < end; i++ {
		cursor := ""
		st := a.theme.Value
		prefix := "  "
		if i == a.paramFocus {
			cursor = "_"
			st = a.theme.StatusWarn
			prefix = "> "
		}
		row := fmt.Sprintf("%s{{%s}} = %s%s", prefix, a.paramNames[i], a.paramValues[i], cursor)
		if i == a.paramFocus {
			lines = append(lines, st.Render(tailRunes(row, innerW)))
		} else {
			lines = append(lines, st.Render(truncateRunes(row, innerW)))
		}
	}
	return a.modalFrame(innerW+4, strings.Join(lines, "\n"))
}

func (a *App) renderRun(bodyH int) string {
	innerW := clampInt(84, 20, maxInt(20, a.width-8))
	state := a.theme.StatusOK.Render("FINISHED")
	if a.runActive {
		state = a.theme.StatusWarn.Render("RUNNING")
	} else if a.runErr != "" {
		state = a.theme.StatusErr.Render(truncateRunes("ERROR: "+a.runErr, maxInt(10, innerW/2)))
	}
	stateW := lipgloss.Width(state)
	titleW := maxInt(8, innerW-stateW-2)
	lines := []string{
		a.theme.ModalTitle.Render(truncateRunes("CONSOLE: "+a.runName, titleW)) + "  " + state,
	}
	maxOut := maxInt(2, bodyH-8)
	start := a.runScroll
	if a.runActive && len(a.runLines) > maxOut {
		start = len(a.runLines) - maxOut
	}
	if start >= len(a.runLines) {
		start = 0
	}
	end := minInt(len(a.runLines), start+maxOut)
	for _, l := range a.runLines[start:end] {
		lines = append(lines, a.theme.Value.Render(truncateRunes(l, innerW)))
	}
	if a.runActive {
		lines = append(lines, a.theme.StatusWarn.Render(tailRunes("stdin> "+a.runInput+"_", innerW)))
		lines = append(lines, a.theme.Muted.Render(truncateRunes("Enter: send stdin | Ctrl+C: cancel", innerW)))
	} else {
		lines = append(lines, a.theme.Muted.Render(truncateRunes("j/k: scroll | Esc/Enter/q: back", innerW)))
	}
	return a.modalFrame(innerW+4, strings.Join(lines, "\n"))
}

func (a *App) renderVersions(bodyH int) string {
	innerW := clampInt(76, 20, maxInt(20, a.width-8))
	lines := []string{a.theme.ModalTitle.Render(truncateRunes("VERSIONS: "+a.detail.Name, innerW))}
	if len(a.versions) == 0 {
		lines = append(lines, a.theme.Muted.Render("No recorded versions."))
	} else {
		maxRows := maxInt(2, bodyH-7)
		start, end := windowBounds(a.versionCursor, len(a.versions), maxRows)
		for i := start; i < end; i++ {
			v := a.versions[i]
			prefix := "  "
			st := a.theme.Item
			if i == a.versionCursor {
				prefix = "> "
				st = a.theme.ItemSelected.Width(innerW)
			}
			row := fmt.Sprintf("%sv%d [%s] %s (%d cmds)", prefix, v.Version, v.Operation, v.CreatedAt, len(v.Commands))
			lines = append(lines, st.Render(truncateRunes(row, innerW)))
		}
	}
	lines = append(lines, a.theme.Muted.Render(truncateRunes("r/Enter: rollback | d: delete | Esc: back", innerW)))
	return a.modalFrame(innerW+4, strings.Join(lines, "\n"))
}

func (a *App) renderMenu(bodyH int) string {
	innerW := clampInt(76, 20, maxInt(20, a.width-8))
	lines := []string{a.theme.ModalTitle.Render("ACTIONS PALETTE")}
	showHint := innerW >= 54
	maxRows := maxInt(1, bodyH-6)
	start, end := windowBounds(a.menuCursor, len(menuEntries), maxRows)
	for i := start; i < end; i++ {
		e := menuEntries[i]
		prefix := "  "
		st := a.theme.Item
		if i == a.menuCursor {
			prefix = "> "
			st = a.theme.ItemSelected.Width(innerW)
		}
		row := prefix + e.Label
		if showHint {
			row += " - " + e.Hint
		}
		lines = append(lines, st.Render(truncateRunes(row, innerW)))
	}
	if a.statusSnapshot != "" && bodyH >= 16 {
		lines = append(lines, a.theme.Code.Render(truncateRunes(a.statusSnapshot, maxInt(10, innerW-2))))
	}
	lines = append(lines, a.theme.Muted.Render(truncateRunes("Enter: run action | Esc: close", innerW)))
	return a.modalFrame(innerW+4, strings.Join(lines, "\n"))
}

func (a *App) renderMenuInput() string {
	innerW := clampInt(68, 20, maxInt(20, a.width-8))
	lines := []string{
		a.theme.ModalTitle.Render(truncateRunes(a.menuPrompt, innerW)),
		a.theme.StatusWarn.Render(tailRunes("> "+a.menuInput+"_", innerW)),
	}
	if a.menuAction == MenuImportSet {
		lines = append(lines, a.theme.Label.Render("Conflict (Tab): ")+a.theme.StatusWarn.Render(importPolicies[a.menuPolicyIdx]))
	}
	lines = append(lines, a.theme.Muted.Render(truncateRunes("Enter: submit | Esc: back", innerW)))
	return a.modalFrame(innerW+4, strings.Join(lines, "\n"))
}

func (a *App) renderConfirm() string {
	innerW := clampInt(64, 20, maxInt(20, a.width-8))
	lines := []string{
		a.theme.StatusWarn.Render(truncateRunes("CONFIRM: "+a.confirmTitle, innerW)),
		a.theme.Value.Render(truncateRunes(a.confirmMessage, innerW)),
		a.renderConfirmHint(innerW),
	}
	return a.modalFrame(innerW+4, strings.Join(lines, "\n"))
}

func (a *App) renderConfirmHint(innerW int) string {
	if innerW < 37 {
		return a.theme.KeyHint.Render("[y/Enter]") + a.theme.Muted.Render(" Yes  ") + a.theme.KeyHint.Render("[n/Esc]") + a.theme.Muted.Render(" No")
	}
	return a.theme.KeyHint.Render("[y / Enter]") + a.theme.Muted.Render(" Confirm  ") + a.theme.KeyHint.Render("[n / Esc]") + a.theme.Muted.Render(" Cancel")
}

func (a *App) renderHelp(bodyH int) string {
	innerW := clampInt(72, 20, maxInt(20, a.width-8))
	all := []string{
		"j/k, Up/Down  Move selection",
		"Enter / r     Run selected set (prompts {{params}})",
		"/             Filter by name, desc, or #tag",
		"n / e / d     Create, edit, or delete command set",
		"v / m         Version history / Actions palette",
		"t / R         Toggle theme / Reload registry",
		"? / q         Toggle help / Quit (Esc closes modals)",
	}
	lines := []string{a.theme.ModalTitle.Render(truncateRunes("KRNR SHORTCUTS", innerW))}
	maxRows := maxInt(2, bodyH-6)
	for i, row := range all {
		if i >= maxRows {
			break
		}
		lines = append(lines, truncateRunes(row, innerW))
	}
	lines = append(lines, a.theme.Muted.Render(truncateRunes("Press Esc or ? to return.", innerW)))
	return a.modalFrame(innerW+4, strings.Join(lines, "\n"))
}

func (a *App) renderFooter() string {
	hints := a.footerHints()
	avail := maxInt(8, a.width-2)
	line := joinFittingHints(hints, " | ", avail)
	return a.theme.Footer.Width(a.width).MaxWidth(a.width).Render(line)
}

func (a *App) footerHints() []string {
	switch a.mode {
	case ModeFilter:
		return []string{"Type to filter", "#tag supported", "Enter apply", "Esc clear"}
	case ModeEditor:
		return []string{"Tab next field", "Ctrl+S save", "Esc cancel"}
	case ModeParams:
		return []string{"Tab next", "Enter run", "Esc cancel"}
	case ModeRun:
		if a.runActive {
			return []string{"Enter send stdin", "Ctrl+C cancel"}
		}
		return []string{"j/k scroll", "Esc/Enter/q back"}
	case ModeVersions:
		return []string{"j/k select", "r/Enter rollback", "d delete", "Esc back"}
	case ModeMenu:
		return []string{"j/k select", "Enter run", "Esc close"}
	case ModeMenuInput:
		return []string{"Tab policy", "Enter submit", "Esc back"}
	case ModeConfirm:
		return []string{"y/Enter confirm", "n/Esc cancel"}
	case ModeHelp:
		return []string{"Esc/? close"}
	default:
		return []string{"j/k move", "Enter run", "/ filter", "n new", "e edit", "d del", "v hist", "m menu", "t theme", "? help", "q quit"}
	}
}

func joinFittingHints(hints []string, sep string, maxW int) string {
	var out string
	for _, h := range hints {
		candidate := h
		if out != "" {
			candidate = out + sep + h
		}
		if len([]rune(candidate)) > maxW {
			break
		}
		out = candidate
	}
	if out == "" && len(hints) > 0 {
		return truncateRunes(hints[0], maxW)
	}
	return out
}

func windowBounds(cursor, total, maxRows int) (int, int) {
	if total <= maxRows {
		return 0, total
	}
	start := cursor - maxRows/2
	if start < 0 {
		start = 0
	}
	if start+maxRows > total {
		start = total - maxRows
	}
	return start, start + maxRows
}

func truncateRunes(s string, maxW int) string {
	if maxW <= 0 {
		return ""
	}
	r := []rune(s)
	if len(r) <= maxW {
		return s
	}
	if maxW <= 3 {
		return string(r[:maxW])
	}
	return string(r[:maxW-3]) + "..."
}

func tailRunes(s string, maxW int) string {
	r := []rune(s)
	if len(r) <= maxW {
		return s
	}
	return string(r[len(r)-maxW:])
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
