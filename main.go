// Package main is the entrypoint for the krnr CLI and TUI binary.
package main

import (
	"os"

	"github.com/VoxDroid/krnr/cmd"
)

var (
	execute = cmd.Execute
	osExit  = os.Exit
)

func main() {
	if err := execute(); err != nil {
		osExit(1)
	}
}
