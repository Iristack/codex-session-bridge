package cli

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
)

func TestTextHelp(t *testing.T) {
	for _, args := range []string{
		"--format json", "version --help --format json", "help version --format json", "help",
		"help SECRET --help", "SECRET --help", "version --format SECRET --help",
	} {
		var out, diag bytes.Buffer
		if code := Run(context.Background(), strings.Fields(args), &out, &diag, Build{}); code != 0 || !strings.Contains(out.String(), "Usage:") || strings.Contains(out.String(), "SECRET") || diag.Len() != 0 {
			t.Errorf("%s: %d %q %q", args, code, out.String(), diag.String())
		}
	}
}

func TestInvalidHelpInput(t *testing.T) {
	for _, args := range []string{"help SECRET", "help version SECRET", "help version --format SECRET", "version --SECRET --help"} {
		var out, diag bytes.Buffer
		if code := Run(context.Background(), strings.Fields(args), &out, &diag, Build{}); code != 2 || out.Len() != 0 || diag.Len() == 0 || strings.Contains(diag.String(), "SECRET") {
			t.Errorf("%s: code %d, stdout size %d, stderr %q", args, code, out.Len(), diag.String())
		}
	}
}

func TestOutputErrors(t *testing.T) {
	for _, args := range []string{"", "--help", "help", "help version", "version --help", "version", "version --format json"} {
		var diag bytes.Buffer
		if code := Run(context.Background(), strings.Fields(args), failedWriter{}, &diag, Build{}); code != 1 || strings.Contains(diag.String(), "SECRET") || strings.Count(diag.String(), "\n") != 1 {
			t.Errorf("%q: %d %q", args, code, diag.String())
		}
	}
}

type failedWriter struct{}

func (failedWriter) Write([]byte) (int, error) { return 0, errors.New("SECRET") }

type shortWriter struct{}

func (shortWriter) Write(p []byte) (int, error) { return len(p) / 2, nil }

func TestShortWrite(t *testing.T) {
	var diag bytes.Buffer
	if code := Run(context.Background(), []string{"version"}, shortWriter{}, &diag, Build{}); code != 1 {
		t.Fatalf("short write: %d", code)
	}
}
