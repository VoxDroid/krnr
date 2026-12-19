package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/VoxDroid/krnr/internal/version"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print krnr version information",
	Run: func(_ *cobra.Command, _ []string) {
		_, _ = fmt.Fprintln(stdoutDst, version.Info())
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
