// Package ui implements the krnr v2.0.0 interactive Bubble Tea Terminal UI workbench.
package ui

import "github.com/charmbracelet/lipgloss"

// ThemeName identifies a built-in TUI color theme.
type ThemeName string

const (
	// ThemeAmber is the default Carbon Amber studio theme.
	ThemeAmber ThemeName = "amber"
	// ThemeHighContrast is a high-contrast accessible terminal theme.
	ThemeHighContrast ThemeName = "high-contrast"
)

// Theme holds all Lip Gloss styles for consistent rendering across every TUI mode.
type Theme struct {
	Name          ThemeName
	Header        lipgloss.Style
	HeaderBadge   lipgloss.Style
	HeaderMeta    lipgloss.Style
	Pane          lipgloss.Style
	PaneActive    lipgloss.Style
	PaneTitle     lipgloss.Style
	Item          lipgloss.Style
	ItemSelected  lipgloss.Style
	Tag           lipgloss.Style
	Label         lipgloss.Style
	Value         lipgloss.Style
	Muted         lipgloss.Style
	Code          lipgloss.Style
	Modal         lipgloss.Style
	ModalTitle    lipgloss.Style
	Input         lipgloss.Style
	InputActive   lipgloss.Style
	StatusOK      lipgloss.Style
	StatusErr     lipgloss.Style
	StatusWarn    lipgloss.Style
	Footer        lipgloss.Style
	KeyHint       lipgloss.Style
}

// NewTheme returns the Lip Gloss style set for the requested ThemeName.
func NewTheme(name ThemeName) Theme {
	accent := lipgloss.Color("#F59E0B")
	border := lipgloss.Color("#2D3340")
	fg := lipgloss.Color("#E6EDF3")
	muted := lipgloss.Color("#8B949E")
	surface := lipgloss.Color("#161B22")
	okColor := lipgloss.Color("#10B981")
	errColor := lipgloss.Color("#EF4444")
	warnColor := lipgloss.Color("#F59E0B")

	if name == ThemeHighContrast {
		accent = lipgloss.Color("#FACC15")
		border = lipgloss.Color("#FFFFFF")
		fg = lipgloss.Color("#FFFFFF")
		muted = lipgloss.Color("#D1D5DB")
		surface = lipgloss.Color("#000000")
		okColor = lipgloss.Color("#4ADE80")
		errColor = lipgloss.Color("#F87171")
		warnColor = lipgloss.Color("#FACC15")
	} else {
		name = ThemeAmber
	}

	return Theme{
		Name: name,
		Header: lipgloss.NewStyle().
			Foreground(fg).
			Background(surface).
			Bold(true).
			Padding(0, 1),
		HeaderBadge: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#0B0E14")).
			Background(accent).
			Bold(true).
			Padding(0, 1),
		HeaderMeta: lipgloss.NewStyle().
			Foreground(muted).
			Background(surface).
			Padding(0, 1),
		Pane: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(border).
			Padding(0, 1),
		PaneActive: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(accent).
			Padding(0, 1),
		PaneTitle: lipgloss.NewStyle().
			Foreground(accent).
			Bold(true),
		Item: lipgloss.NewStyle().
			Foreground(fg),
		ItemSelected: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#0B0E14")).
			Background(accent).
			Bold(true),
		Tag: lipgloss.NewStyle().
			Foreground(accent),
		Label: lipgloss.NewStyle().
			Foreground(muted).
			Bold(true),
		Value: lipgloss.NewStyle().
			Foreground(fg),
		Muted: lipgloss.NewStyle().
			Foreground(muted),
		Code: lipgloss.NewStyle().
			Foreground(fg).
			Background(surface).
			Padding(0, 1),
		Modal: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(accent).
			Padding(1, 2),
		ModalTitle: lipgloss.NewStyle().
			Foreground(accent).
			Bold(true),
		Input: lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(border).
			Padding(0, 1),
		InputActive: lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(accent).
			Padding(0, 1),
		StatusOK: lipgloss.NewStyle().
			Foreground(okColor).
			Bold(true),
		StatusErr: lipgloss.NewStyle().
			Foreground(errColor).
			Bold(true),
		StatusWarn: lipgloss.NewStyle().
			Foreground(warnColor).
			Bold(true),
		Footer: lipgloss.NewStyle().
			Foreground(muted).
			Background(surface).
			Padding(0, 1),
		KeyHint: lipgloss.NewStyle().
			Foreground(accent).
			Bold(true),
	}
}
