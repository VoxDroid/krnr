package ui

import (
	"os"
	"regexp"
	"strings"

	"github.com/VoxDroid/krnr/internal/tui/adapters"
)

// ScreenMode represents the active finite-state screen in the TUI workbench.
type ScreenMode int

// Supported TUI screen modes.
const (
	ModeBrowse ScreenMode = iota
	ModeFilter
	ModeEditor
	ModeParams
	ModeRun
	ModeVersions
	ModeMenu
	ModeMenuInput
	ModeConfirm
	ModeHelp
)

// ConfirmKind identifies which destructive or high-impact action awaits confirmation.
type ConfirmKind int

// Supported confirmation dialog kinds.
const (
	ConfirmNone ConfirmKind = iota
	ConfirmDeleteSet
	ConfirmRollbackVersion
	ConfirmDeleteVersion
	ConfirmImportDBOverwrite
	ConfirmUninstall
)

// MenuAction identifies an item in the Actions command palette.
type MenuAction int

// Supported Actions palette entries.
const (
	MenuExportSet MenuAction = iota
	MenuExportDB
	MenuImportSet
	MenuImportDB
	MenuStatus
	MenuInstall
	MenuUninstall
	MenuToggleTheme
	MenuReload
)

type menuEntry struct {
	Action MenuAction
	Label  string
	Hint   string
}

var menuEntries = []menuEntry{
	{MenuExportSet, "Export selected command set", "Save active set to a portable .db file"},
	{MenuExportDB, "Export full database", "Back up all command sets and versions"},
	{MenuImportSet, "Import command set", "Merge or rename sets from an exported .db"},
	{MenuImportDB, "Import full database", "Replace local database (confirmation required)"},
	{MenuStatus, "Inspect installation status", "Check user/system binary and PATH"},
	{MenuInstall, "Install krnr binary", "Copy krnr to user bin directory"},
	{MenuUninstall, "Uninstall krnr binary", "Remove installed binary (confirmation required)"},
	{MenuToggleTheme, "Toggle color theme", "Switch between Carbon Amber and High Contrast"},
	{MenuReload, "Reload registry", "Refresh command sets from SQLite"},
}

var paramTokenRe = regexp.MustCompile(`\{\{([A-Za-z0-9_.-]+)\}\}`)

// ExtractParams returns unique parameter names found in commands in order of first appearance.
func ExtractParams(commands []string) []string {
	seen := make(map[string]bool)
	var out []string
	for _, cmd := range commands {
		matches := paramTokenRe.FindAllStringSubmatch(cmd, -1)
		for _, m := range matches {
			name := m[1]
			if !seen[name] {
				seen[name] = true
				out = append(out, name)
			}
		}
	}
	return out
}

// SubstituteParams replaces {{key}} tokens in commands with values from vals.
// Values prefixed with "env:" resolve from os.Getenv.
func SubstituteParams(commands []string, vals map[string]string) []string {
	out := make([]string, len(commands))
	for i, cmd := range commands {
		out[i] = paramTokenRe.ReplaceAllStringFunc(cmd, func(tok string) string {
			key := tok[2 : len(tok)-2]
			v, ok := vals[key]
			if !ok {
				return tok
			}
			if strings.HasPrefix(v, "env:") {
				return os.Getenv(strings.TrimPrefix(v, "env:"))
			}
			return v
		})
	}
	return out
}

// FilterSets filters command sets by fuzzy query and optional #tag tokens.
func FilterSets(sets []adapters.CommandSetSummary, query string) []adapters.CommandSetSummary {
	q := strings.TrimSpace(query)
	if q == "" {
		return sets
	}
	tokens := strings.Fields(strings.ToLower(q))
	var tagFilters []string
	var textFilters []string
	for _, tok := range tokens {
		if strings.HasPrefix(tok, "#") && len(tok) > 1 {
			tagFilters = append(tagFilters, tok[1:])
		} else {
			textFilters = append(textFilters, tok)
		}
	}

	var out []adapters.CommandSetSummary
	for _, s := range sets {
		if !matchesTags(s.Tags, tagFilters) {
			continue
		}
		haystack := strings.ToLower(s.Name + " " + s.Description + " " + strings.Join(s.Tags, " "))
		matched := true
		for _, tf := range textFilters {
			if !strings.Contains(haystack, tf) {
				matched = false
				break
			}
		}
		if matched {
			out = append(out, s)
		}
	}
	return out
}

func matchesTags(tags []string, required []string) bool {
	for _, req := range required {
		found := false
		for _, t := range tags {
			if strings.Contains(strings.ToLower(t), req) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// ParseTags splits a comma-separated tag list into clean trimmed unique tags.
func ParseTags(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	seen := make(map[string]bool)
	var out []string
	for _, p := range parts {
		t := strings.TrimSpace(p)
		if t == "" || seen[t] {
			continue
		}
		seen[t] = true
		out = append(out, t)
	}
	return out
}

// SplitCommands splits multi-line command input into trimmed non-empty command strings.
func SplitCommands(raw string) []string {
	lines := strings.Split(raw, "\n")
	var out []string
	for _, l := range lines {
		t := strings.TrimSpace(l)
		if t != "" {
			out = append(out, t)
		}
	}
	return out
}
