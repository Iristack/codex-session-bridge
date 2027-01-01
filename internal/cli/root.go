package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"runtime"

	"github.com/spf13/cobra"
)

type Build struct {
	Version   string `json:"version"`
	Commit    string `json:"commit"`
	BuildTime string `json:"build_time"`
}

type options struct {
	home, format, level string
}

var (
	errOutput = errors.New("failed to write output")
	errLevel  = errors.New("use --log-level debug, info, warn or error")
	errFormat = errors.New("use --format text or json")
)

// Run keeps diagnostics separate from command output. Never log raw arguments
// or underlying errors, which may contain credentials or session content.
func Run(args []string, out, diagnostics io.Writer, build Build) int {
	var opts options
	var level slog.LevelVar
	logger := slog.New(slog.NewTextHandler(diagnostics, &slog.HandlerOptions{Level: &level}))
	root := &cobra.Command{
		Use:           "csb",
		Short:         "Codex Session Bridge",
		SilenceErrors: true,
		SilenceUsage:  true,
		Args:          cobra.NoArgs,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			switch opts.level {
			case "debug", "info", "warn", "error":
			default:
				return errLevel
			}
			if opts.format != "text" && opts.format != "json" {
				return errFormat
			}
			return level.UnmarshalText([]byte(opts.level))
		},
		RunE: func(cmd *cobra.Command, args []string) error { return cmd.Help() },
	}
	root.CompletionOptions.DisableDefaultCmd = true
	root.SetArgs(args)
	root.SetOut(out)
	root.SetErr(diagnostics)
	flags := root.PersistentFlags()
	flags.StringVar(&opts.home, "codex-home", "", "Codex data directory (for session commands)")
	flags.StringVar(&opts.format, "format", "text", "Output format (text, json)")
	flags.StringVar(&opts.level, "log-level", "info", "Log level (debug, info, warn, error)")
	root.AddCommand(&cobra.Command{
		Use: "version", Short: "Print version information", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			info := struct {
				Build
				GoVersion string `json:"go_version"`
				Platform  string `json:"platform"`
			}{build, runtime.Version(), runtime.GOOS + "/" + runtime.GOARCH}
			var err error
			if opts.format == "json" {
				err = json.NewEncoder(out).Encode(info)
			} else {
				_, err = fmt.Fprintf(out, "csb %s\ncommit: %s\nbuilt: %s\ngo: %s\nplatform: %s\n", info.Version, info.Commit, info.BuildTime, info.GoVersion, info.Platform)
			}
			if err != nil {
				return errOutput
			}
			return nil
		},
	})
	if err := root.Execute(); err != nil {
		if errors.Is(err, errOutput) {
			logger.Error(errOutput.Error())
			return 1
		}
		switch err {
		case errLevel, errFormat:
			logger.Error(err.Error())
		default:
			logger.Error("invalid command or arguments; see csb --help")
		}
		return 2
	}
	return 0
}
