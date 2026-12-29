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
