package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestCommands(t *testing.T) {
	home := t.TempDir() + "/missing"
	t.Setenv("CODEX_HOME", home)
	for _, tc := range []struct{ args, want string }{
		{"", "Usage:"}, {"--help", "--codex-home"}, {"version", "csb 1.2.3"}, {"version --codex-home " + home, "csb 1.2.3"},
	} {
		var out, diag bytes.Buffer
		if code := Run(strings.Fields(tc.args), &out, &diag, Build{Version: "1.2.3"}); code != 0 || !strings.Contains(out.String(), tc.want) || diag.Len() != 0 {
			t.Errorf("%q: %d %q %q", tc.args, code, out.String(), diag.String())
		}
	}
}

func TestJSON(t *testing.T) {
	var out, diag bytes.Buffer
	build := Build{"1.2.3", "abc", "2026-01-01T00:00:00Z"}
	code := Run([]string{"--log-level", "debug", "version", "--format=json"}, &out, &diag, build)
	var got map[string]string
	if code != 0 || json.Unmarshal(out.Bytes(), &got) != nil || got["version"] != build.Version || got["commit"] != build.Commit || got["build_time"] != build.BuildTime || got["go_version"] == "" || got["platform"] == "" {
		t.Fatalf("%d %s %s", code, out.String(), diag.String())
	}
}

func TestInvalidInputIsPrivate(t *testing.T) {
	for _, args := range []string{"SECRET", "version SECRET", "version --format SECRET", "--log-level SECRET", "version --SECRET=token", "--log-level debug version SECRET"} {
		var out, diag bytes.Buffer
		if code := Run(strings.Fields(args), &out, &diag, Build{}); code != 2 || out.Len() != 0 || diag.Len() == 0 || strings.Contains(diag.String(), "SECRET") || strings.Contains(diag.String(), "token") {
			t.Errorf("%s: %d %s %s", args, code, out.String(), diag.String())
		}
	}
}

type failedWriter struct{}

func (failedWriter) Write([]byte) (int, error) { return 0, errors.New("SECRET") }
func TestWriteFailure(t *testing.T) {
	var diag bytes.Buffer
	if code := Run([]string{"version"}, failedWriter{}, &diag, Build{}); code != 1 || strings.Contains(diag.String(), "SECRET") {
		t.Fatalf("%d %s", code, diag.String())
	}
}
