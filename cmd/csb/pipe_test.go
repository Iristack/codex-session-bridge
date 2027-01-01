//go:build unix

package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
)

func TestClosedStdoutPipe(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "csb")
	if output, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build csb: %v\n%s", err, output)
	}

	// Close the reader before starting csb so even a short write hits a broken pipe.
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	if err := reader.Close(); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"version"}, {"--help"}, {"help", "version"}} {
		cmd := exec.Command(bin, args...)
		cmd.Stdout = writer
		var exit *exec.ExitError
		if err := cmd.Run(); !errors.As(err, &exit) || exit.Sys().(syscall.WaitStatus).Signal() != syscall.SIGPIPE {
			t.Errorf("csb %v: got %v, want SIGPIPE", args, err)
		}
	}
}
