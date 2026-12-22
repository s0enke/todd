// Package vcstest is the VCS port's test support (#1666): the contract
// rows, which every adapter of the port answers in its own tests (Check),
// and the in-memory adapter (Memory), which core unit tests use in place
// of git. A row is a repository state, a question and git's answer, as
// real git gave it.
package vcstest

import (
	"fmt"
	"maps"
	"path/filepath"

	"github.com/s0enke/todd/internal/vcs"
)

// State is a repository: its files by slash path from the repo top. A
// file's content is its path and a newline, unless Content gives another.
type State struct {
	Tracked   []string // committed in HEAD
	Untracked []string // on disk only
	NoRepo    bool     // the files lie in a dir that no repo holds

	Content  map[string]string // the content of a Tracked or Untracked file, in HEAD and on disk
	Earlier  map[string]string // the files of a commit before HEAD, with their content; nil: HEAD is the first
	NoCommit bool              // the repo has no commit: Tracked are staged only
	Upstream Rev               // the commit HEAD's upstream branch points at; NoRev: no upstream
	Disk     map[string]string // the content on disk of a file, where it is not HEAD's
	Gone     []string          // Tracked files deleted on disk
	Ignored  []string          // untracked files on disk that the repo's exclude file lists
}

// Rev names a commit of a State; the adapter of a row gives its id (Revs).
type Rev int

const (
	NoRev      Rev = iota // no commit
	HeadRev               // HEAD
	EarlierRev            // the commit before HEAD (State.Earlier)
)

// Revs are an adapter's ids of a State's commits.
type Revs struct{ Head, Earlier string }

// Of is r's id; "" for NoRev.
func (v Revs) Of(r Rev) string {
	switch r {
	case HeadRev:
		return v.Head
	case EarlierRev:
		return v.Earlier
	}
	return ""
}

// Row is one question about a State and git's answer.
type Row struct {
	Name     string
	State    State
	Root     string          // the project root, a slash path from the repo top; "" = the top
	Patterns string          // IgnoredBy's patterns
	Want     map[string]bool // IgnoredBy's answer; nil = none
}

// repo is the state most rows ask about: a name in several dirs, a
// project root below the top, and untracked files.
var repo = State{
	Tracked:   []string{"a.go", "d/a.go", "d/b.go", "sub/a.go", "sub/notes.md", "sub/d/c.go"},
	Untracked: []string{"new.go", "sub/new.go"},
}

// Rows are the contract rows of the VCS port.
var Rows = []Row{
	{Name: "a name matches at every depth", State: repo, Patterns: "a.go\n", Want: map[string]bool{"a.go": true, "d/a.go": true, "sub/a.go": true}},
	{Name: "a path matches that file only", State: repo, Patterns: "d/a.go\n", Want: map[string]bool{"d/a.go": true}},
	{Name: "an untracked file counts", State: repo, Patterns: "new.go\n", Want: map[string]bool{"new.go": true, "sub/new.go": true}},
	{Name: "a name below a project root", State: repo, Root: "sub", Patterns: "a.go\n", Want: map[string]bool{"a.go": true}},
	{Name: "a path counts from the repo top", State: repo, Root: "sub", Patterns: "sub/a.go\n", Want: map[string]bool{"a.go": true}},
	{Name: "a path from the project root matches nothing", State: repo, Root: "sub", Patterns: "d/c.go\n"},
	{Name: "a file outside the project root", State: repo, Root: "sub", Patterns: "d/a.go\n"},
	{Name: "a file that does not exist", State: repo, Patterns: "nope.go\n"},
	{Name: "no patterns", State: repo, Patterns: ""},
	{Name: "a blank line matches nothing", State: repo, Patterns: "d/b.go\n\nnew.go\n", Want: map[string]bool{"d/b.go": true, "new.go": true, "sub/new.go": true}},
	{Name: "no newline at the end", State: repo, Patterns: "d/b.go", Want: map[string]bool{"d/b.go": true}},
	{Name: "outside a repo", State: State{Untracked: []string{"a.go"}, NoRepo: true}, Patterns: "a.go\n"},
}

// Check asks v the row's question about the project at Root below top,
// the dir of the row's state, and tells an answer that is not Want.
func (r Row) Check(v vcs.VCS, top string) error {
	if got := v.IgnoredBy(filepath.Join(top, filepath.FromSlash(r.Root)), r.Patterns); !maps.Equal(got, r.Want) {
		return fmt.Errorf("IgnoredBy(%q, %q) = %v, want %v", r.Root, r.Patterns, got, r.Want)
	}
	return nil
}
