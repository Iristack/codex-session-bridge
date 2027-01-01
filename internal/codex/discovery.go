// Package codex discovers local Codex storage without reading session contents.
package codex

import (
	"cmp"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
)

type HomeSource string

const (
	Explicit    HomeSource = "explicit"
	Environment HomeSource = "environment"
	Default     HomeSource = "default"
)

type DirectoryStatus string

const (
	DirectoryPresent      DirectoryStatus = "present"
	DirectoryMissing      DirectoryStatus = "missing"
	DirectoryInaccessible DirectoryStatus = "inaccessible"
	DirectoryInvalidType  DirectoryStatus = "invalid_type"
	DirectorySymlink      DirectoryStatus = "symlink"
)

type Directory struct {
	Name   string
	Status DirectoryStatus
}

type IssueCode string

const (
	UnknownLayout       IssueCode = "unknown_layout"
	UnsupportedSymlink  IssueCode = "unsupported_symlink"
	InvalidFileType     IssueCode = "invalid_file_type"
	MetadataUnavailable IssueCode = "metadata_unavailable"
	AccessDenied        IssueCode = "access_denied"
)

type DiscoveryIssue struct {
	Code   IssueCode
	Target string // Fixed directory name, "database" or "home".
}

type Layout struct {
	Home             string
	Source           HomeSource
	Database         DatabaseDiscovery
	Sessions         Directory
	ArchivedSessions Directory
	Attachments      Directory
	Issues           []DiscoveryIssue
}

var ErrNotDirectory = errors.New("Codex home must be a directory")

func resolveHome(home string) (string, HomeSource, error) {
	source := Explicit
	if home == "" {
		source = Environment
		home = os.Getenv("CODEX_HOME")
		if home == "" {
			source = Default
			user, err := os.UserHomeDir()
			if err != nil {
				return "", source, err
			}
			home = user + string(os.PathSeparator) + ".codex"
		}
	}
	// Join and Abs would clean ".." before resolving symlinks in HOME or PWD.
	if !filepath.IsAbs(home) {
		cwd, err := os.Getwd()
		if err != nil {
			return "", source, err
		}
		home = cwd + string(os.PathSeparator) + home
	}
	resolved, err := filepath.EvalSymlinks(home)
	return resolved, source, err
}

// Discover returns observations, not a persistent handle or a verified index.
// A non-nil error invalidates the entire result.
func Discover(ctx context.Context, home string) (Layout, error) {
	if err := ctx.Err(); err != nil {
		return Layout{}, err
	}
	path, source, err := resolveHome(home)
	if err != nil {
		return Layout{}, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return Layout{}, err
	}
	if !info.IsDir() {
		return Layout{}, ErrNotDirectory
	}
	root, err := os.OpenRoot(path)
	if err != nil {
		return Layout{}, err
	}
	defer root.Close()
	l := Layout{Home: path, Source: source}
	if source != Explicit && externalSQLiteHome(info) {
		l.Issues = append(l.Issues, DiscoveryIssue{ExternalSQLiteHome, databaseTarget})
	}
	if err := l.listDatabases(ctx, root); err != nil {
		return Layout{}, err
	}
	l.selectDatabase()
	for _, d := range []struct {
		name string
		dest *Directory
	}{
		{"sessions", &l.Sessions}, {"archived_sessions", &l.ArchivedSessions}, {"attachments", &l.Attachments},
	} {
		if err := ctx.Err(); err != nil {
			return Layout{}, err
		}
		*d.dest = l.directory(root, d.name)
	}
	if len(l.Database.Candidates) == 0 && l.Sessions.Status != DirectoryPresent && l.ArchivedSessions.Status != DirectoryPresent {
		l.Issues = append(l.Issues, DiscoveryIssue{UnknownLayout, "home"})
	}
	slices.SortFunc(l.Issues, func(a, b DiscoveryIssue) int {
		return cmp.Or(cmp.Compare(a.Target, b.Target), cmp.Compare(a.Code, b.Code))
	})
	l.Issues = slices.Compact(l.Issues)
	if err := ctx.Err(); err != nil {
		return Layout{}, err
	}
	return l, nil
}

// Compare only directory identity. Never enumerate a separate SQLite home.
func externalSQLiteHome(home fs.FileInfo) bool {
	path := os.Getenv("CODEX_SQLITE_HOME")
	if path == "" {
		return false
	}
	info, err := os.Stat(path)
	return err != nil || !os.SameFile(home, info)
}

func (l *Layout) listDatabases(ctx context.Context, root *os.Root) error {
	dir, err := root.Open(".")
	if err != nil {
		return err
	}
	defer dir.Close()
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		names, err := dir.Readdirnames(128)
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		for _, name := range names {
			if err := ctx.Err(); err != nil {
				return err
			}
			version, ok := parseStateVersion(name)
			if !ok {
				continue
			}
			if version == 0 {
				l.Issues = append(l.Issues, DiscoveryIssue{VersionOverflow, databaseTarget})
				continue
			}
			mode, err := metadata(root, name)
			l.addDatabase(name, version, mode, err)
		}
	}
}

func metadata(root *os.Root, name string) (fs.FileMode, error) {
	info, err := root.Lstat(name)
	if err != nil {
		return 0, err
	}
	return info.Mode(), nil
}

func metadataIssue(err error) IssueCode {
	if errors.Is(err, fs.ErrPermission) {
		return AccessDenied
	}
	return MetadataUnavailable
}

func (l *Layout) directory(root *os.Root, name string) Directory {
	mode, err := metadata(root, name)
	var code IssueCode
	var status DirectoryStatus
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return Directory{name, DirectoryMissing}
	case err != nil:
		status, code = DirectoryInaccessible, metadataIssue(err)
	case mode&fs.ModeSymlink != 0:
		status, code = DirectorySymlink, UnsupportedSymlink
	case !mode.IsDir():
		status, code = DirectoryInvalidType, InvalidFileType
	default:
		return Directory{name, DirectoryPresent}
	}
	l.Issues = append(l.Issues, DiscoveryIssue{code, name})
	return Directory{name, status}
}
