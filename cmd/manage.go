package cmd

import (
	"database/sql"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/VoxDroid/krnr/internal/executor"
	"github.com/VoxDroid/krnr/internal/registry"
	interactive "github.com/VoxDroid/krnr/internal/utils"
)

var createTempFile = os.CreateTemp

var openEditorFunc = func(initial string) (string, error) {
	f, err := createTempFile("", "krnr-edit-*.txt")
	if err != nil {
		return "", err
	}
	name := f.Name()
	defer func() { _ = os.Remove(name) }()
	_, _ = f.WriteString(initial)
	_ = f.Close()
	if err := interactive.OpenEditor(name); err != nil {
		return "", err
	}
	b, err := os.ReadFile(name)
	return string(b), err
}

var editCmd = &cobra.Command{
	Use:   "edit <name>",
	Short: "Edit commands of an existing command set",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmdsFlags, _ := cmd.Flags().GetStringArray("command")
		return withRepo(func(_ *sql.DB, repo *registry.Repository) error {
			cs, err := repo.GetCommandSetByName(args[0])
			if err != nil {
				return err
			}
			if cs == nil {
				return fmt.Errorf("command set '%s' not found", args[0])
			}
			var nextCmds []string
			if cmd.Flags().Changed("command") {
				for _, c := range cmdsFlags {
					if t := strings.TrimSpace(executor.Sanitize(c)); t != "" {
						nextCmds = append(nextCmds, t)
					}
				}
			} else {
				lines := make([]string, len(cs.Commands))
				for i, c := range cs.Commands {
					lines[i] = c.Command
				}
				edited, err := openEditorFunc(strings.Join(lines, "\n") + "\n")
				if err != nil {
					return err
				}
				for _, l := range strings.Split(edited, "\n") {
					if t := strings.TrimSpace(executor.Sanitize(l)); t != "" && !strings.HasPrefix(t, "#") {
						nextCmds = append(nextCmds, t)
					}
				}
			}
			if len(nextCmds) == 0 {
				return fmt.Errorf("at least one non-empty command is required")
			}
			if err := repo.ReplaceCommands(cs.ID, nextCmds); err != nil {
				return err
			}
			_, _ = fmt.Fprintf(stdoutDst, "updated '%s' with %d commands\n", cs.Name, len(nextCmds))
			return nil
		})
	},
}

var deleteCmd = &cobra.Command{
	Use:   "delete <name>",
	Short: "Delete a saved command set permanently",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		yesFlag, _ := cmd.Flags().GetBool("yes")
		return withRepo(func(_ *sql.DB, repo *registry.Repository) error {
			cs, err := repo.GetCommandSetByName(args[0])
			if err != nil {
				return err
			}
			if cs == nil {
				return fmt.Errorf("command set '%s' not found", args[0])
			}
			if !yesFlag && !confirmPrompt(fmt.Sprintf("Delete '%s' permanently?", args[0])) {
				_, _ = fmt.Fprintln(stdoutDst, "aborted")
				return nil
			}
			if err := repo.DeleteCommandSet(args[0]); err != nil {
				return err
			}
			_, _ = fmt.Fprintf(stdoutDst, "deleted '%s'\n", args[0])
			return nil
		})
	},
}

var tagCmd = &cobra.Command{
	Use:   "tag",
	Short: "Manage tags on command sets",
}

var tagAddCmd = &cobra.Command{
	Use:   "add <name> <tag>",
	Short: "Add a tag to a command set",
	Args:  cobra.ExactArgs(2),
	RunE: func(_ *cobra.Command, args []string) error {
		return withRepo(func(_ *sql.DB, repo *registry.Repository) error {
			cs, err := repo.GetCommandSetByName(args[0])
			if err != nil {
				return err
			}
			if cs == nil {
				return fmt.Errorf("command set '%s' not found", args[0])
			}
			if err := repo.AddTagToCommandSet(cs.ID, args[1]); err != nil {
				return err
			}
			_, _ = fmt.Fprintf(stdoutDst, "added tag '%s' to '%s'\n", args[1], args[0])
			return nil
		})
	},
}

var tagRemoveCmd = &cobra.Command{
	Use:   "remove <name> <tag>",
	Short: "Remove a tag from a command set",
	Args:  cobra.ExactArgs(2),
	RunE: func(_ *cobra.Command, args []string) error {
		return withRepo(func(_ *sql.DB, repo *registry.Repository) error {
			cs, err := repo.GetCommandSetByName(args[0])
			if err != nil {
				return err
			}
			if cs == nil {
				return fmt.Errorf("command set '%s' not found", args[0])
			}
			if err := repo.RemoveTagFromCommandSet(cs.ID, args[1]); err != nil {
				return err
			}
			_, _ = fmt.Fprintf(stdoutDst, "removed tag '%s' from '%s'\n", args[1], args[0])
			return nil
		})
	},
}

var historyCmd = &cobra.Command{
	Use:   "history <name>",
	Short: "Show version history for a command set",
	Args:  cobra.ExactArgs(1),
	RunE: func(_ *cobra.Command, args []string) error {
		return withRepo(func(_ *sql.DB, repo *registry.Repository) error {
			vers, err := repo.ListVersionsByName(args[0])
			if err != nil {
				return err
			}
			if len(vers) == 0 {
				return fmt.Errorf("no version history found for '%s'", args[0])
			}
			for _, v := range vers {
				_, _ = fmt.Fprintf(stdoutDst, "v%d  [%s]  %s  (%d commands)\n", v.Version, v.Operation, v.CreatedAt, len(v.Commands))
			}
			return nil
		})
	},
}

var rollbackCmd = &cobra.Command{
	Use:   "rollback <name>",
	Short: "Roll back a command set to a previous version",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		vnum, _ := cmd.Flags().GetInt("version")
		if vnum <= 0 {
			return fmt.Errorf("--version must be a positive integer")
		}
		return withRepo(func(_ *sql.DB, repo *registry.Repository) error {
			if err := repo.ApplyVersionByName(args[0], vnum); err != nil {
				return err
			}
			_, _ = fmt.Fprintf(stdoutDst, "rolled back %s to v%d\n", args[0], vnum)
			return nil
		})
	},
}

func init() {
	editCmd.Flags().StringArrayP("command", "c", []string{}, "Replace commands non-interactively (repeatable)")
	rootCmd.AddCommand(editCmd)

	deleteCmd.Flags().Bool("yes", false, "Assume yes for confirmation prompt")
	rootCmd.AddCommand(deleteCmd)

	tagCmd.AddCommand(tagAddCmd, tagRemoveCmd)
	rootCmd.AddCommand(tagCmd)

	rootCmd.AddCommand(historyCmd)

	rollbackCmd.Flags().Int("version", 0, "Version number to roll back to")
	rootCmd.AddCommand(rollbackCmd)
}
