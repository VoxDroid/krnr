package cmd

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/VoxDroid/krnr/cmd/tui/ui"
	"github.com/VoxDroid/krnr/internal/executor"
	"github.com/VoxDroid/krnr/internal/registry"
	"github.com/VoxDroid/krnr/internal/security"
)

func parseParamFlags(raw []string) (map[string]string, error) {
	out := make(map[string]string, len(raw))
	for _, entry := range raw {
		idx := strings.Index(entry, "=")
		if idx <= 0 {
			return nil, fmt.Errorf("invalid --param %q: expected name=value", entry)
		}
		out[entry[:idx]] = entry[idx+1:]
	}
	return out, nil
}

var runCmd = &cobra.Command{
	Use:   "run <name>",
	Short: "Execute a saved command set",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		dry, _ := cmd.Flags().GetBool("dry-run")
		confirmFlag, _ := cmd.Flags().GetBool("confirm")
		verbose, _ := cmd.Flags().GetBool("verbose")
		force, _ := cmd.Flags().GetBool("force")
		suppress, _ := cmd.Flags().GetBool("suppress-command")
		showStderr, _ := cmd.Flags().GetBool("show-stderr")
		shellFlag, _ := cmd.Flags().GetString("shell")
		paramFlags, _ := cmd.Flags().GetStringArray("param")

		params, err := parseParamFlags(paramFlags)
		if err != nil {
			return err
		}

		return withRepo(func(_ *sql.DB, repo *registry.Repository) error {
			cs, err := repo.GetCommandSetByName(args[0])
			if err != nil {
				return err
			}
			if cs == nil {
				return fmt.Errorf("command set '%s' not found", args[0])
			}
			rawCmds := make([]string, len(cs.Commands))
			for i, c := range cs.Commands {
				rawCmds[i] = c.Command
			}
			resolved := ui.SubstituteParams(rawCmds, params)

			if !force {
				for _, c := range resolved {
					if err := security.CheckAllowed(c); err != nil {
						return fmt.Errorf("refusing to run potentially dangerous command '%s': %w (use --force to override)", c, err)
					}
				}
			}

			if confirmFlag && !confirmPrompt(fmt.Sprintf("Run '%s' (%d commands)?", cs.Name, len(resolved))) {
				_, _ = fmt.Fprintln(stdoutDst, "aborted")
				return nil
			}

			runner := &executor.Executor{DryRun: dry, Verbose: verbose, Shell: shellFlag, Force: force}
			errOut := io.Discard
			if showStderr {
				errOut = stderrDst
			}
			for _, c := range resolved {
				if !suppress {
					_, _ = fmt.Fprintf(stdoutDst, "-> %s\n", c)
				}
				if err := runner.Execute(context.Background(), c, "", stdinSrc, stdoutDst, errOut); err != nil {
					return err
				}
			}

			return nil
		})
	},
}

func init() {
	runCmd.Flags().Bool("dry-run", false, "Do not actually execute commands")
	runCmd.Flags().Bool("confirm", false, "Ask for confirmation before running")
	runCmd.Flags().Bool("verbose", false, "Verbose output")
	runCmd.Flags().Bool("force", false, "Override safety checks and force execution")
	runCmd.Flags().Bool("suppress-command", false, "Suppress printing each command before execution")
	runCmd.Flags().Bool("show-stderr", false, "Show command stderr output")
	runCmd.Flags().String("shell", "", "Override shell to execute commands (e.g., pwsh, bash, cmd)")
	runCmd.Flags().StringArray("param", []string{}, "Parameter values as name=value (supports env:VAR)")
	rootCmd.AddCommand(runCmd)
}
