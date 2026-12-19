package cmd

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/VoxDroid/krnr/internal/exporter"
	"github.com/VoxDroid/krnr/internal/importer"
	"github.com/VoxDroid/krnr/internal/install"
	"github.com/VoxDroid/krnr/internal/registry"
	"github.com/VoxDroid/krnr/internal/user"
)

var (
	planUninstallFunc = install.PlanUninstall
	uninstallFunc     = install.Uninstall
	getStatusFunc     = install.GetStatus
)

var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "Export the full database or a single command set",
}

var exportDbCmd = &cobra.Command{
	Use:   "db",
	Short: "Export the entire SQLite database",
	RunE: func(cmd *cobra.Command, _ []string) error {
		dst, _ := cmd.Flags().GetString("dst")
		if dst == "" {
			dst = fmt.Sprintf("krnr-%s.db", time.Now().Format("2006-01-02"))
		}
		if err := exporter.ExportDatabase(dst); err != nil {
			return err
		}
		_, _ = fmt.Fprintf(stdoutDst, "exported database to %s\n", dst)
		return nil
	},
}

var exportSetCmd = &cobra.Command{
	Use:   "set <name>",
	Short: "Export a single command set to a portable .db file",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		dst, _ := cmd.Flags().GetString("dst")
		if dst == "" {
			base := filepath.Base(strings.ReplaceAll(args[0], "\\", "/"))
			if base == "." || base == "/" || base == ".." {
				base = "export"
			}
			dst = base + ".db"
		}
		return withRepo(func(conn *sql.DB, _ *registry.Repository) error {
			if err := exporter.ExportCommandSet(conn, args[0], dst); err != nil {
				return err
			}
			_, _ = fmt.Fprintf(stdoutDst, "exported '%s' to %s\n", args[0], dst)
			return nil
		})
	},
}

var importCmd = &cobra.Command{
	Use:   "import",
	Short: "Import a full database or exported command set",
}

var importDbCmd = &cobra.Command{
	Use:   "db <src>",
	Short: "Import a full database file",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		overwrite, _ := cmd.Flags().GetBool("overwrite")
		onConflict, _ := cmd.Flags().GetString("on-conflict")
		dedupe, _ := cmd.Flags().GetBool("dedupe")
		opts := importer.ImportOptions{OnConflict: onConflict, Dedupe: dedupe}
		if err := importer.ImportDatabase(args[0], overwrite, opts); err != nil {
			return err
		}
		_, _ = fmt.Fprintf(stdoutDst, "imported database from %s\n", args[0])
		return nil
	},
}

var importSetCmd = &cobra.Command{
	Use:   "set <src>",
	Short: "Import command set(s) from an exported .db file",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		onConflict, _ := cmd.Flags().GetString("on-conflict")
		dedupe, _ := cmd.Flags().GetBool("dedupe")
		opts := importer.ImportOptions{OnConflict: onConflict, Dedupe: dedupe}
		if err := importer.ImportCommandSet(args[0], opts); err != nil {
			return err
		}
		_, _ = fmt.Fprintf(stdoutDst, "imported command set(s) from %s\n", args[0])
		return nil
	},
}

var installCmd = &cobra.Command{
	Use:   "install",
	Short: "Install the krnr binary into user or system bin",
	RunE: func(cmd *cobra.Command, _ []string) error {
		userFlag, _ := cmd.Flags().GetBool("user")
		sysFlag, _ := cmd.Flags().GetBool("system")
		pathFlag, _ := cmd.Flags().GetString("path")
		fromFlag, _ := cmd.Flags().GetString("from")
		dryFlag, _ := cmd.Flags().GetBool("dry-run")
		checkFlag, _ := cmd.Flags().GetBool("check")
		addPath, _ := cmd.Flags().GetBool("add-to-path")
		yesFlag, _ := cmd.Flags().GetBool("yes")
		if cmd.Flags().Changed("user") && userFlag && sysFlag {
			return fmt.Errorf("cannot specify both --user and --system")
		}
		if sysFlag && !cmd.Flags().Changed("user") {
			userFlag = false
		}

		opts := install.Options{
			User:      userFlag,
			System:    sysFlag,
			Path:      pathFlag,
			From:      fromFlag,
			DryRun:    dryFlag,
			Check:     checkFlag,
			AddToPath: addPath,
			Yes:       yesFlag,
		}
		actions, err := install.ExecuteInstall(opts)
		if err != nil {
			return err
		}
		for _, a := range actions {
			_, _ = fmt.Fprintln(stdoutDst, a)
		}
		return nil
	},
}

var uninstallCmd = &cobra.Command{
	Use:   "uninstall",
	Short: "Uninstall the installed krnr binary",
	RunE: func(cmd *cobra.Command, _ []string) error {
		dryFlag, _ := cmd.Flags().GetBool("dry-run")
		yesFlag, _ := cmd.Flags().GetBool("yes")
		verboseFlag, _ := cmd.Flags().GetBool("verbose")
		if dryFlag {
			actions, err := planUninstallFunc()
			if err != nil {
				return err
			}
			for _, a := range actions {
				_, _ = fmt.Fprintln(stdoutDst, a)
			}
			return nil
		}
		if !yesFlag && !confirmPrompt("Uninstall krnr binary?") {
			_, _ = fmt.Fprintln(stdoutDst, "aborted")
			return nil
		}
		actions, err := uninstallFunc(verboseFlag)
		if err != nil {
			return err
		}
		for _, a := range actions {
			_, _ = fmt.Fprintln(stdoutDst, a)
		}
		return nil
	},
}

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show krnr installation and PATH status",
	RunE: func(_ *cobra.Command, _ []string) error {
		st, err := getStatusFunc()
		if err != nil {
			return err
		}
		_, _ = fmt.Fprintf(stdoutDst, "User:   %s (installed=%v, onPATH=%v)\n", st.UserPath, st.UserInstalled, st.UserOnPath)
		_, _ = fmt.Fprintf(stdoutDst, "System: %s (installed=%v, onPATH=%v)\n", st.SystemPath, st.SystemInstalled, st.SystemOnPath)
		return nil
	},
}

var whoamiCmd = &cobra.Command{
	Use:   "whoami",
	Short: "View or configure stored author metadata",
	RunE: func(_ *cobra.Command, _ []string) error {
		p, ok, err := user.GetProfile()
		if err != nil {
			return err
		}
		if !ok {
			_, _ = fmt.Fprintln(stdoutDst, "No author profile configured. Run: krnr whoami set -n \"Your Name\"")
			return nil
		}
		if strings.TrimSpace(p.Email) != "" {
			_, _ = fmt.Fprintf(stdoutDst, "%s <%s>\n", p.Name, p.Email)
		} else {
			_, _ = fmt.Fprintf(stdoutDst, "%s\n", p.Name)
		}
		return nil
	},
}

var whoamiSetCmd = &cobra.Command{
	Use:   "set",
	Short: "Set stored author name and optional email",
	RunE: func(cmd *cobra.Command, _ []string) error {
		name, _ := cmd.Flags().GetString("name")
		email, _ := cmd.Flags().GetString("email")
		if strings.TrimSpace(name) == "" {
			return fmt.Errorf("--name is required")
		}
		name = strings.TrimSpace(name)
		email = strings.TrimSpace(email)
		if err := user.SetProfile(user.Profile{Name: name, Email: email}); err != nil {
			return err
		}
		if email != "" {
			_, _ = fmt.Fprintf(stdoutDst, "saved author profile: %s <%s>\n", name, email)
		} else {
			_, _ = fmt.Fprintf(stdoutDst, "saved author profile: %s\n", name)
		}
		return nil
	},
}

var whoamiClearCmd = &cobra.Command{
	Use:   "clear",
	Short: "Clear stored author profile",
	RunE: func(_ *cobra.Command, _ []string) error {
		if err := user.ClearProfile(); err != nil {
			return err
		}
		_, _ = fmt.Fprintln(stdoutDst, "cleared author profile")
		return nil
	},
}

func init() {
	exportDbCmd.Flags().String("dst", "", "Destination file path for exported DB")
	exportSetCmd.Flags().String("dst", "", "Destination file path for exported command set")
	exportCmd.AddCommand(exportDbCmd, exportSetCmd)
	rootCmd.AddCommand(exportCmd)

	importDbCmd.Flags().Bool("overwrite", false, "Overwrite the active database file if it exists")
	importDbCmd.Flags().String("on-conflict", "rename", "Conflict policy: rename|skip|overwrite|merge")
	importDbCmd.Flags().Bool("dedupe", false, "Dedupe identical commands when merging")
	importSetCmd.Flags().String("on-conflict", "rename", "Conflict policy: rename|skip|overwrite|merge")
	importSetCmd.Flags().Bool("dedupe", false, "Dedupe identical commands when merging")
	importCmd.AddCommand(importDbCmd, importSetCmd)
	rootCmd.AddCommand(importCmd)

	installCmd.Flags().BoolP("user", "u", true, "Install into user-local bin")
	installCmd.Flags().Bool("system", false, "Install system-wide")
	installCmd.Flags().String("path", "", "Custom target directory")
	installCmd.Flags().String("from", "", "Source binary path")
	installCmd.Flags().BoolP("dry-run", "n", false, "Show planned actions without executing")
	installCmd.Flags().Bool("check", false, "Check installability only")
	installCmd.Flags().Bool("yes", false, "Assume yes for prompts")
	installCmd.Flags().Bool("add-to-path", false, "Add target directory to PATH")
	rootCmd.AddCommand(installCmd)

	uninstallCmd.Flags().BoolP("dry-run", "n", false, "Show planned actions without executing")
	uninstallCmd.Flags().Bool("yes", false, "Assume yes for confirmation prompt")
	uninstallCmd.Flags().Bool("verbose", false, "Verbose diagnostic output")
	rootCmd.AddCommand(uninstallCmd)

	rootCmd.AddCommand(statusCmd)

	whoamiSetCmd.Flags().StringP("name", "n", "", "Author name (required)")
	whoamiSetCmd.Flags().StringP("email", "e", "", "Author email (optional)")
	whoamiCmd.AddCommand(whoamiSetCmd, whoamiClearCmd)
	rootCmd.AddCommand(whoamiCmd)
}
