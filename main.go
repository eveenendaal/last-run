// Command lastrun tracks when tasks were last run — start/complete times,
// history, duration thresholds, and an interactive status TUI. State is kept in
// a single SQLite database.
package main

import (
	"os"

	"github.com/eveenendaal/last-run/internal/cli"
)

// version is injected at build time via -ldflags "-X main.version=...".
var version = "dev"

func main() {
	os.Exit(cli.ExitCode(cli.Execute(version)))
}
