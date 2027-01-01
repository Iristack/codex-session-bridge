package cli

import (
	"context"
	"io"
	"log/slog"

	"github.com/spf13/cobra"
)

type options struct {
	home, format, level string
}

func Run(ctx context.Context, args []string, out, diagnostics io.Writer, build Build) int {
	var level slog.LevelVar
	logger := slog.New(slog.NewTextHandler(diagnostics, &slog.HandlerOptions{Level: &level}))
	root := newRootCmd(build, &level)
	root.SetArgs(append([]string{}, args...))
	stdout := &outputWriter{dst: out}
	root.SetOut(stdout)
	// Cobra's help renderer may print raw writer errors. Report them once below.
	root.SetErr(io.Discard)
	err := ctx.Err()
	if err == nil {
		err = root.ExecuteContext(ctx)
	}
	if stdout.failed {
		err = errOutput
	}
	if err == nil {
		return 0
	}
	code, message := classify(err)
	logger.Error(message)
	return code
}

func newRootCmd(build Build, level *slog.LevelVar) *cobra.Command {
	var opts options
	root := &cobra.Command{
		Use:           "csb",
		Short:         "Codex Session Bridge",
		SilenceErrors: true,
		SilenceUsage:  true,
		Args:          usageArgs(cobra.NoArgs),
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			switch opts.level {
			case "debug", "info", "warn", "error":
			default:
				return errLevel
			}
			if opts.format != "text" && opts.format != "json" {
				return errFormat
			}
			if err := level.UnmarshalText([]byte(opts.level)); err != nil {
				return errLevel
			}
			return cmd.Context().Err()
		},
		RunE: func(cmd *cobra.Command, args []string) error { return cmd.Help() },
	}
	root.CompletionOptions.DisableDefaultCmd = true
	root.SetFlagErrorFunc(func(*cobra.Command, error) error { return errUsage })
	flags := root.PersistentFlags()
	flags.StringVar(&opts.home, "codex-home", "", "Codex data directory (for session commands)")
	flags.StringVar(&opts.format, "format", "text", "Output format (text, json)")
	flags.StringVar(&opts.level, "log-level", "info", "Log level (debug, info, warn, error)")
	root.SetHelpCommand(newHelpCmd())
	root.AddCommand(newVersionCmd(build, &opts.format))
	return root
}
