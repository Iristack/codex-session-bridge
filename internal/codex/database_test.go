package codex

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

func fixture(t *testing.T, names ...string) string {
	t.Helper()
	home := t.TempDir()
	for _, name := range names {
		if err := os.WriteFile(filepath.Join(home, name), []byte("fixture"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return home
}

func TestDatabase(t *testing.T) {
	const known = "state_5.sqlite"
	for _, tt := range []struct {
		name      string
		files     []string
		versions  []int
		recommend bool
		issue     IssueCode
	}{
		{"missing", nil, nil, false, IndexMissing},
		{"known", []string{known}, []int{5}, true, ""},
		{"older", []string{known, "state_4.sqlite"}, []int{4, 5}, true, UnknownVersion},
		{"newer", []string{"state_10.sqlite", known, "state_6.sqlite"}, []int{5, 6, 10}, false, NewerUnknownVersion},
		{"unknown", []string{"state_6.sqlite"}, []int{6}, false, NoSupportedVersion},
		{"overflow", []string{known, "state_999999999999999999999999.sqlite"}, []int{5}, false, VersionOverflow},
		{"ignore", []string{known, "state_05.sqlite", "state_0.sqlite", "state_5.sqlite-wal", "state_5.sqlite-shm", "state_5.sqlite.bak", "logs_1.sqlite", "state_-1.sqlite", "state_test.sqlite", "state_6.db"}, []int{5}, true, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			home := fixture(t, tt.files...)
			got := discover(t, home)
			if !reflect.DeepEqual(got, discover(t, home)) {
				t.Fatal("unstable result")
			}
			var versions []int
			for _, c := range got.Database.Candidates {
				versions = append(versions, c.Version)
			}
			rec := got.Database.Recommended
			if !slices.Equal(versions, tt.versions) || (rec != nil) != tt.recommend || rec != nil && rec.Name != known {
				t.Fatalf("unexpected selection %+v", got)
			}
			if tt.issue != "" {
				requireIssue(t, got, tt.issue)
			}
		})
	}
}

func TestBlockedDatabase(t *testing.T) {
	for _, mode := range []fs.FileMode{fs.ModeDir, fs.ModeNamedPipe, fs.ModeSocket, fs.ModeDevice, fs.ModeSymlink} {
		var l Layout
		l.addDatabase("state_5.sqlite", 5, 0, nil)
		l.addDatabase("state_6.sqlite", 6, mode, nil)
		l.selectDatabase()
		if l.Database.Recommended != nil || len(l.Database.Candidates) != 1 {
			t.Fatalf("accepted %v", mode)
		}
	}
	var l Layout
	l.addDatabase("state_5.sqlite", 5, 0, nil)
	l.addDatabase("state_6.sqlite", 6, 0, errors.New("metadata unavailable"))
	l.selectDatabase()
	requireIssue(t, l, MetadataUnavailable)
	if l.Database.Recommended != nil {
		t.Fatal("silently downgraded")
	}
}
