// Package version provides build and release version metadata for krnr.
package version

import "fmt"

// Version, Commit, and BuildDate are populated at build time via -ldflags.
var (
	Version   = "v2.0.0"
	Commit    = "none"
	BuildDate = "unknown"
)

// Info returns a human-readable build summary.
func Info() string {
	return fmt.Sprintf("krnr %s (commit: %s, built: %s)", Version, Commit, BuildDate)
}
