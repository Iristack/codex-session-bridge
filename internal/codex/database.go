package codex

import (
	"cmp"
	"io/fs"
	"regexp"
	"slices"
	"strconv"
)

type Candidate struct {
	Name    string
	Version int
}

type DatabaseDiscovery struct {
	Candidates  []Candidate
	Recommended *Candidate
}

const databaseTarget = "database"

const (
	IndexMissing        IssueCode = "index_missing"
	UnknownVersion      IssueCode = "unknown_version"
	NoSupportedVersion  IssueCode = "no_supported_version"
	NewerUnknownVersion IssueCode = "newer_unknown_version"
	VersionOverflow     IssueCode = "version_overflow"
	ExternalSQLiteHome  IssueCode = "external_sqlite_home"
)

// Codex codex-rs/state/src/sqlite.rs defines STATE_DB_FILENAME as state_5.sqlite.
// Recognizing this filename says nothing about the actual schema or freshness.
const knownVersion = 5

var stateName = regexp.MustCompile(`^state_([1-9][0-9]*)\.sqlite$`)

// A matching name with version zero indicates overflow.
func parseStateVersion(name string) (int, bool) {
	match := stateName.FindStringSubmatch(name)
	if match == nil {
		return 0, false
	}
	v, err := strconv.Atoi(match[1])
	if err != nil {
		return 0, true
	}
	return v, true
}

func (l *Layout) addDatabase(name string, version int, mode fs.FileMode, err error) {
	var code IssueCode
	switch {
	case err != nil:
		code = metadataIssue(err)
	case mode&fs.ModeSymlink != 0:
		code = UnsupportedSymlink
	case !mode.IsRegular():
		code = InvalidFileType
	default:
		l.Database.Candidates = append(l.Database.Candidates, Candidate{name, version})
		return
	}
	l.Issues = append(l.Issues, DiscoveryIssue{code, databaseTarget})
}

func (l *Layout) selectDatabase() {
	db := &l.Database
	slices.SortFunc(db.Candidates, func(a, b Candidate) int { return cmp.Compare(a.Version, b.Version) })
	// Ambiguous storage or an unverified state entry prevents automatic fallback.
	blocked := slices.ContainsFunc(l.Issues, func(i DiscoveryIssue) bool { return i.Target == databaseTarget })
	var known *Candidate
	for i, c := range db.Candidates {
		if c.Version == knownVersion {
			known = &db.Candidates[i]
		}
	}
	var code IssueCode
	switch {
	case len(db.Candidates) == 0:
		if blocked {
			return
		}
		code = IndexMissing
	case known == nil:
		code = NoSupportedVersion
	case db.Candidates[len(db.Candidates)-1].Version > known.Version:
		code = NewerUnknownVersion
	default:
		if !blocked {
			db.Recommended = known
		}
		if len(db.Candidates) == 1 {
			return
		}
		code = UnknownVersion
	}
	l.Issues = append(l.Issues, DiscoveryIssue{code, databaseTarget})
}
