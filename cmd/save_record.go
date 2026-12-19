package cmd

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/VoxDroid/krnr/internal/executor"
	"github.com/VoxDroid/krnr/internal/nameutil"
	"github.com/VoxDroid/krnr/internal/recorder"
	"github.com/VoxDroid/krnr/internal/registry"
	"github.com/VoxDroid/krnr/internal/user"
)

var saveCmd = &cobra.Command{
	Use:   "save <name>",
	Short: "Save a new reusable command set",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name, _ := nameutil.SanitizeName(args[0])
		if err := nameutil.ValidateName(name); err != nil {
			return err
		}
		desc, _ := cmd.Flags().GetString("description")
		cmds, _ := cmd.Flags().GetStringArray("command")
		authorFlag, _ := cmd.Flags().GetString("author")
		authorEmailFlag, _ := cmd.Flags().GetString("author-email")
		if len(cmds) == 0 {
			return fmt.Errorf("at least one --command (-c) is required")
		}
		clean := make([]string, 0, len(cmds))
		for _, c := range cmds {
			s := executor.Sanitize(c)
			if strings.TrimSpace(s) == "" {
				continue
			}
			clean = append(clean, s)
		}
		if len(clean) == 0 {
			return fmt.Errorf("at least one non-empty command is required")
		}
		if authorFlag == "" {
			if prof, ok, err := user.GetProfile(); err == nil && ok {
				authorFlag = prof.Name
				if authorEmailFlag == "" {
					authorEmailFlag = prof.Email
				}
			}
		}
		return withRepo(func(_ *sql.DB, repo *registry.Repository) error {
			if _, err := repo.CreateCommandSet(name, strPtr(desc), strPtr(authorFlag), strPtr(authorEmailFlag), clean); err != nil {
				return err
			}
			_, _ = fmt.Fprintf(stdoutDst, "saved '%s' with %d commands\n", name, len(clean))
			return nil
		})
	},
}

var recordCmd = &cobra.Command{
	Use:   "record <name>",
	Short: "Record commands interactively line by line until EOF or :end",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name, _ := nameutil.SanitizeName(args[0])
		if err := nameutil.ValidateName(name); err != nil {
			return err
		}
		desc, _ := cmd.Flags().GetString("description")
		_, _ = fmt.Fprintln(stdoutDst, "Enter commands, one per line. End with :end or EOF.")
		cmds, err := recorder.RecordCommands(stdinSrc)
		if err != nil {
			return err
		}
		if len(cmds) == 0 {
			return fmt.Errorf("no commands recorded")
		}
		prof, _, _ := user.GetProfile()
		return withRepo(func(_ *sql.DB, repo *registry.Repository) error {
			if _, err := repo.CreateCommandSet(name, strPtr(desc), strPtr(prof.Name), strPtr(prof.Email), cmds); err != nil {
				return err
			}
			_, _ = fmt.Fprintf(stdoutDst, "saved '%s' with %d commands\n", name, len(cmds))
			return nil
		})
	},
}

func init() {
	saveCmd.Flags().StringP("description", "d", "", "Description for the command set")
	saveCmd.Flags().StringArrayP("command", "c", []string{}, "Command to add to the set (repeatable)")
	saveCmd.Flags().StringP("author", "a", "", "Author name (overrides stored whoami)")
	saveCmd.Flags().StringP("author-email", "e", "", "Author email (optional)")
	rootCmd.AddCommand(saveCmd)

	recordCmd.Flags().StringP("description", "d", "", "Description for the recorded command set")
	rootCmd.AddCommand(recordCmd)
}
