// Package cmd implements the Cobra CLI commands for krnr.
package cmd

import (
	"bufio"
	"database/sql"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/VoxDroid/krnr/internal/db"
	"github.com/VoxDroid/krnr/internal/registry"
)

var (
	initDBFunc           = db.InitDB
	stdinSrc   io.Reader = os.Stdin
	stdoutDst  io.Writer = os.Stdout
	stderrDst  io.Writer = os.Stderr
)

var rootCmd = &cobra.Command{
	Use:          "krnr",
	SilenceUsage: true,
	Short:        "krnr — local-first command set registry, runner, and TUI workbench",
	Long:         "krnr saves, tags, versions, parameterizes, and executes reusable shell command sets backed by SQLite.",
	RunE: func(cmd *cobra.Command, _ []string) error {
		if who, _ := cmd.Flags().GetBool("whoami"); who {
			_, _ = fmt.Fprintln(stdoutDst, "VoxDroid")
			return nil
		}
		return cmd.Help()
	},
}

func init() {
	rootCmd.PersistentFlags().Bool("whoami", false, "Show project author handle")
	_ = rootCmd.PersistentFlags().MarkHidden("whoami")
}

// Execute runs the root Cobra command.
func Execute() error {
	return rootCmd.Execute()
}

func withRepo(fn func(conn *sql.DB, repo *registry.Repository) error) error {
	conn, err := initDBFunc()
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	return fn(conn, registry.NewRepository(conn))
}

func confirmPrompt(prompt string) bool {
	_, _ = fmt.Fprintf(stdoutDst, "%s [y/N]: ", prompt)
	r := bufio.NewReader(stdinSrc)
	line, _ := r.ReadString('\n')
	ans := strings.ToLower(strings.TrimSpace(line))
	return ans == "y" || ans == "yes"
}

func strPtr(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return &s
}
