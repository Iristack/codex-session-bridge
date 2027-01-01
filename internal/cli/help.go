package cli

import "github.com/spf13/cobra"

func newHelpCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "help [command]",
		Short: "Help about any command",
		RunE: func(cmd *cobra.Command, args []string) error {
			target, rest, err := cmd.Root().Find(args)
			if err != nil || len(rest) != 0 {
				return errUsage
			}
			target.InitDefaultHelpFlag()
			return target.Help()
		},
	}
}
