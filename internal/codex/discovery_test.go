package codex

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func discover(t *testing.T, home string) Layout {
	t.Helper()
	l, err := Discover(t.Context(), home)
	if err != nil {
		t.Fatal(err)
	}
	if l.Database.Recommended == nil {
		for _, i := range l.Issues {
			if i.Target == databaseTarget {
				return l
			}
		}
		t.Fatal("unexplained empty recommendation")
	}
	return l
}

func requireIssue(t *testing.T, l Layout, code IssueCode) {
	t.Helper()
	for _, i := range l.Issues {
		if i.Code == code {
			return
		}
	}
	t.Fatalf("missing %s in %+v", code, l.Issues)
}

func TestSources(t *testing.T) {
	home := fixture(t, "state_5.sqlite")
	other := fixture(t, "state_5.sqlite")
	t.Setenv("CODEX_HOME", other)
	t.Setenv("CODEX_SQLITE_HOME", other)
	link := filepath.Join(other, "backup")
	if err := os.Symlink(home, link); err != nil {
		t.Fatal(err)
	}
	l := discover(t, link)
	resolved, _ := filepath.EvalSymlinks(home)
	if l.Home != resolved || l.Source != Explicit || l.Database.Recommended == nil {
		t.Fatal(l)
	}
	if l = discover(t, ""); l.Source != Environment || l.Database.Recommended == nil {
		t.Fatal(l)
	}
	t.Setenv("CODEX_SQLITE_HOME", home)
	l = discover(t, "")
	requireIssue(t, l, ExternalSQLiteHome)
	if l.Database.Recommended != nil {
		t.Fatal(l)
	}
	t.Setenv("CODEX_HOME", "")
	t.Setenv("CODEX_SQLITE_HOME", "")
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	if err := os.Mkdir(filepath.Join(home, ".codex"), 0700); err != nil {
		t.Fatal(err)
	}
	l = discover(t, "")
	if l.Source != Default {
		t.Fatal(l)
	}
	requireIssue(t, l, UnknownLayout)
}

func TestRootErrors(t *testing.T) {
	home := fixture(t, "file")
	t.Setenv("CODEX_HOME", home)
	for name, want := range map[string]error{"missing": fs.ErrNotExist, "file": ErrNotDirectory} {
		if _, err := Discover(t.Context(), filepath.Join(home, name)); !errors.Is(err, want) {
			t.Fatalf("got %v", err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Discover(ctx, home); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestObjects(t *testing.T) {
	home := fixture(t, "state_5.sqlite", "attachments")
	other := fixture(t, "db")
	if err := os.Mkdir(filepath.Join(home, "archived_sessions"), 0700); err != nil {
		t.Fatal(err)
	}
	for name, target := range map[string]string{"sessions": "archived_sessions", "state_6.sqlite": filepath.Join(other, "db"), "state_7.sqlite": "missing"} {
		if err := os.Symlink(target, filepath.Join(home, name)); err != nil {
			t.Fatal(err)
		}
	}
	l := discover(t, home)
	if l.Sessions.Status != DirectorySymlink || l.ArchivedSessions.Status != DirectoryPresent || l.Attachments.Status != DirectoryInvalidType || l.Database.Recommended != nil {
		t.Fatal(l)
	}
	requireIssue(t, l, UnsupportedSymlink)
	requireIssue(t, l, InvalidFileType)
}

func TestRootPermission(t *testing.T) {
	home := t.TempDir()
	if err := os.Chmod(home, 0); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(home, 0700)
	if _, err := os.ReadDir(home); err == nil {
		t.Skip("process can enumerate restricted directories")
	}
	if _, err := Discover(t.Context(), home); !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("expected permission error, got %v", err)
	}
}

func TestPartialLayout(t *testing.T) {
	home := t.TempDir()
	if err := os.Mkdir(filepath.Join(home, "attachments"), 0700); err != nil {
		t.Fatal(err)
	}
	l := discover(t, home)
	requireIssue(t, l, UnknownLayout)
	requireIssue(t, l, IndexMissing)
	if l.Sessions.Status != DirectoryMissing || l.Attachments.Status != DirectoryPresent {
		t.Fatal(l)
	}
	if err := os.Mkdir(filepath.Join(home, "sessions"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "sessions", "state_5.sqlite"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	l = discover(t, home)
	if l.Sessions.Status != DirectoryPresent || len(l.Issues) != 1 || l.Issues[0].Code != IndexMissing {
		t.Fatal(l)
	}
}

func TestReadOnlyDiscovery(t *testing.T) {
	home := fixture(t, "state_5.sqlite", "state_5.sqlite-wal", "state_5.sqlite-shm", "auth.json")
	snapshot := func() map[string][32]byte {
		entries, err := os.ReadDir(home)
		if err != nil {
			t.Fatal(err)
		}
		result := make(map[string][32]byte)
		for _, e := range entries {
			data, err := os.ReadFile(filepath.Join(home, e.Name()))
			if err != nil {
				t.Fatal(err)
			}
			result[e.Name()] = sha256.Sum256(data)
		}
		return result
	}
	before := snapshot()
	discover(t, home)
	if !reflect.DeepEqual(before, snapshot()) {
		t.Fatal("discovery changed files")
	}
}

func TestHomeThroughSymlinkParent(t *testing.T) {
	base := t.TempDir()
	for _, dir := range []string{"actual/child", "actual/.codex", ".codex"} {
		if err := os.MkdirAll(filepath.Join(base, dir), 0700); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(base, "link")
	if err := os.Symlink(filepath.Join(base, "actual", "child"), link); err != nil {
		t.Fatal(err)
	}
	want, err := filepath.EvalSymlinks(filepath.Join(base, "actual", ".codex"))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("CODEX_HOME", "")
	t.Setenv("CODEX_SQLITE_HOME", "")
	t.Run("relative", func(t *testing.T) {
		t.Chdir(link)
		t.Setenv("PWD", link)
		if got := discover(t, filepath.Join("..", ".codex")).Home; got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})
	t.Run("default", func(t *testing.T) {
		parent := link + string(os.PathSeparator) + ".."
		t.Setenv("HOME", parent)
		t.Setenv("USERPROFILE", parent)
		if got := discover(t, "").Home; got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})
}

// Cancel at a deterministic checkpoint without a timer or a production hook.
type cancelDuringScan struct {
	context.Context
	cancel    context.CancelFunc
	remaining int
}

func (c *cancelDuringScan) Err() error {
	c.remaining--
	if c.remaining == 0 {
		c.cancel()
	}
	return c.Context.Err()
}

func TestCancelDuringEnumeration(t *testing.T) {
	names := make([]string, 300)
	for i := range names {
		names[i] = fmt.Sprintf("state_%d.sqlite", i+1)
	}
	home := fixture(t, names...)
	if got := len(discover(t, home).Database.Candidates); got != len(names) {
		t.Fatalf("read %d entries", got)
	}
	before, inspectErr := os.ReadDir("/dev/fd")
	for range 10 {
		ctx, cancel := context.WithCancel(t.Context())
		// One check per entry plus checks at startup and batch boundaries.
		l, err := Discover(&cancelDuringScan{ctx, cancel, 160}, home)
		cancel()
		if !errors.Is(err, context.Canceled) || !reflect.DeepEqual(l, Layout{}) {
			t.Fatalf("expected cancellation with empty layout, got %v", err)
		}
	}
	if inspectErr != nil {
		t.Log("descriptor inspection unavailable")
		return
	}
	after, err := os.ReadDir("/dev/fd")
	if err != nil {
		t.Fatal(err)
	}
	if len(after) > len(before) {
		t.Fatalf("open descriptors increased from %d to %d", len(before), len(after))
	}
}
