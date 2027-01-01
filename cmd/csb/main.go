package main

import (
	"os"

	"github.com/Iristack/codex-session-bridge/internal/cli"
)

var (
	version   = "dev"
	commit    = "unknown"
	buildTime = "unknown"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr, cli.Build{Version: version, Commit: commit, BuildTime: buildTime}))
}
