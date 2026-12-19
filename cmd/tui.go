package cmd

import (
	"context"
	"database/sql"
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"

	"github.com/VoxDroid/krnr/cmd/tui/ui"
	"github.com/VoxDroid/krnr/internal/executor"
	"github.com/VoxDroid/krnr/internal/registry"
	"github.com/VoxDroid/krnr/internal/tui/adapters"
	modelpkg "github.com/VoxDroid/krnr/internal/tui/model"
)

var tuiProgramOpts = func() []tea.ProgramOption {
	return []tea.ProgramOption{tea.WithAltScreen()}
}

var runTUIProgram = func(m *modelpkg.UIModel, theme ui.ThemeName) error {
	p := tea.NewProgram(ui.NewModelWithTheme(m, theme), tuiProgramOpts()...)
	_, err := p.Run()
	return err
}

var tuiCmd = &cobra.Command{
	Use:   "tui",
	Short: "Start the interactive krnr Terminal UI workbench",
	RunE: func(cmd *cobra.Command, _ []string) error {
		themeFlag, _ := cmd.Flags().GetString("theme")
		var themeName ui.ThemeName
		switch themeFlag {
		case "", string(ui.ThemeAmber):
			themeName = ui.ThemeAmber
		case string(ui.ThemeHighContrast):
			themeName = ui.ThemeHighContrast
		default:
			return fmt.Errorf("unknown theme %q (expected amber or high-contrast)", themeFlag)
		}
		return withRepo(func(conn *sql.DB, repo *registry.Repository) error {
			regAdapter := adapters.NewRegistryAdapter(repo)
			execAdapter := adapters.NewExecutorAdapter(executor.New(false, false))
			ieAdapter := adapters.NewImportExportAdapter(conn)
			instAdapter := adapters.NewInstallerAdapter()

			m := modelpkg.New(regAdapter, execAdapter, ieAdapter, instAdapter)
			_ = m.RefreshList(context.Background())
			return runTUIProgram(m, themeName)
		})
	},
}

func init() {
	tuiCmd.Flags().String("theme", "amber", "Color theme: amber | high-contrast")
	rootCmd.AddCommand(tuiCmd)
}
