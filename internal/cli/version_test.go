package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
)

func TestJSON(t *testing.T) {
	var out, diag bytes.Buffer
	build := Build{"1.2.3", "abc", "2026-01-01T00:00:00Z"}
	code := Run(context.Background(), []string{"--log-level", "debug", "version", "--format=json"}, &out, &diag, build)
	var got map[string]string
	if code != 0 || diag.Len() != 0 || json.Unmarshal(out.Bytes(), &got) != nil || got["version"] != build.Version || got["commit"] != build.Commit || got["build_time"] != build.BuildTime || got["go_version"] == "" || got["platform"] == "" {
		t.Fatalf("%d %s %s", code, out.String(), diag.String())
	}
}
