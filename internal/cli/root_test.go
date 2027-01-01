package cli

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestCommands(t *testing.T) {
	home := t.TempDir() + "/missing"
	t.Setenv("CODEX_HOME", home)
	for _, tc := range []struct{ args, want string }{
		{"", "Usage:"}, {"--help", "--codex-home"}, {"version", "csb 1.2.3"}, {"version --codex-home " + home, "csb 1.2.3"},
	} {
		var out, diag bytes.Buffer
		if code := Run(context.Background(), strings.Fields(tc.args), &out, &diag, Build{Version: "1.2.3"}); code != 0 || !strings.Contains(out.String(), tc.want) || diag.Len() != 0 {
			t.Errorf("%q: %d %q %q", tc.args, code, out.String(), diag.String())
		}
	}
}

func TestInvalidInputIsPrivate(t *testing.T) {
	for _, args := range []string{"SECRET", "version --format", "version --help=SECRET", "version SECRET", "version --format SECRET", "--log-level SECRET", "version --SECRET=token", "--log-level debug version SECRET"} {
		var out, diag bytes.Buffer
		if code := Run(context.Background(), strings.Fields(args), &out, &diag, Build{}); code != 2 || out.Len() != 0 || diag.Len() == 0 || strings.Contains(diag.String(), "SECRET") || strings.Contains(diag.String(), "token") {
			t.Errorf("%s: %d %s %s", args, code, out.String(), diag.String())
		}
	}
}

func TestRunIsolation(t *testing.T) {
	var out bytes.Buffer
	if Run(context.Background(), []string{"version", "--format=json"}, &out, io.Discard, Build{}) != 0 {
		t.Fatal("first run failed")
	}
	out.Reset()
	if Run(context.Background(), []string{"version"}, &out, io.Discard, Build{Version: "dev"}) != 0 || !strings.HasPrefix(out.String(), "csb dev\n") {
		t.Fatalf("second run: %q", out.String())
	}
}

func TestCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	root := newRootCmd(Build{}, new(slog.LevelVar))
	root.AddCommand(&cobra.Command{Use: "probe", RunE: func(cmd *cobra.Command, _ []string) error {
		cancel()
		return cmd.Context().Err()
	}})
	root.SetArgs([]string{"probe"})
	if err := root.ExecuteContext(ctx); err != context.Canceled {
		t.Fatalf("cancel during command: %v", err)
	}
	var out, diag bytes.Buffer
	if code := Run(ctx, []string{"version"}, &out, &diag, Build{}); code != 130 || out.Len() != 0 || diag.Len() == 0 {
		t.Fatalf("cancel before command: %d %q %q", code, out.String(), diag.String())
	}
}
