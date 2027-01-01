package cli

import (
	"encoding/json"
	"fmt"
	"runtime"

	"github.com/spf13/cobra"
)

type Build struct {
	Version   string `json:"version"`
	Commit    string `json:"commit"`
	BuildTime string `json:"build_time"`
}

func newVersionCmd(build Build, format *string) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Args:  usageArgs(cobra.NoArgs),
		RunE: func(cmd *cobra.Command, args []string) error {
			info := struct {
				Build
				GoVersion string `json:"go_version"`
				Platform  string `json:"platform"`
			}{build, runtime.Version(), runtime.GOOS + "/" + runtime.GOARCH}
			out := cmd.OutOrStdout()
			if *format == "json" {
				return json.NewEncoder(out).Encode(info)
			}
			_, err := fmt.Fprintf(out, "csb %s\ncommit: %s\nbuilt: %s\ngo: %s\nplatform: %s\n", info.Version, info.Commit, info.BuildTime, info.GoVersion, info.Platform)
			return err
		},
	}
}
