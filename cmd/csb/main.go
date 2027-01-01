package main

import (
	"context"
	"os"
	"os/signal"

	"github.com/Iristack/codex-session-bridge/internal/cli"
)

var (
	version   = "dev"
	commit    = "unknown"
	buildTime = "unknown"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := cli.Run(ctx, os.Args[1:], os.Stdout, os.Stderr, cli.Build{Version: version, Commit: commit, BuildTime: buildTime})
	stop()
	os.Exit(code)
}
