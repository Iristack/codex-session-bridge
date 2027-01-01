package cli

import (
	"context"
	"errors"

	"github.com/spf13/cobra"
)

var (
	errOutput = errors.New("failed to write output")
	errUsage  = errors.New("invalid command or arguments; see csb --help")
	errLevel  = errors.New("use --log-level debug, info, warn or error")
	errFormat = errors.New("use --format text or json")
)

func usageArgs(validate cobra.PositionalArgs) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if err := validate(cmd, args); err != nil {
			return errUsage
		}
		return nil
	}
}

// Only return fixed messages, even when a known error wraps private data.
func classify(err error) (int, string) {
	if errors.Is(err, context.Canceled) {
		return 130, "command cancelled"
	}
	for _, known := range []error{errUsage, errLevel, errFormat} {
		if errors.Is(err, known) {
			return 2, known.Error()
		}
	}
	if errors.Is(err, errOutput) {
		return 1, errOutput.Error()
	}
	return 1, "command execution failed"
}
