package vcstest

import (
	"fmt"
	"path/filepath"

	"github.com/s0enke/todd/internal/vcs"
)

// Projects is what the names of two roots say.
type Projects int

const (
	SameProject Projects = iota // the roots are copies of one project
	TwoProjects                 // each root is a copy of its own
	NoProject                   // neither root has a name
)

// ProjectRow is the Project question about two roots, each in its own repo
// or copy of one, and what git's answers say.
type ProjectRow struct {
	Name         string
	Commits      []string // the root commits of the first HEAD, by message, in the order of its merge; none = no commit
	OtherCommits []string // the same of the other HEAD
	Worktree     bool     // the other is a worktree of the first, with its HEAD
	Clone        bool     // the other is a clone of the first, one commit ahead
	NoRepo       bool     // no repo holds either root
	Root         string   // the first project root, a slash path from the repo top; "" = the top
	OtherRoot    string   // the same of the other
	Want         Projects
}

// ProjectRows are the contract rows of Project.
var ProjectRows = []ProjectRow{
	{Name: "two clones", Commits: []string{"one"}, OtherCommits: []string{"one"}, Clone: true, Want: SameProject},
	{Name: "a worktree", Commits: []string{"one"}, OtherCommits: []string{"one"}, Worktree: true, Want: SameProject},
	{Name: "a root below the top in two clones", Commits: []string{"one"}, OtherCommits: []string{"one"}, Clone: true, Root: "a/b", OtherRoot: "a/b", Want: SameProject},
	{Name: "the top and a root below it", Commits: []string{"one"}, OtherCommits: []string{"one"}, Worktree: true, OtherRoot: "a", Want: TwoProjects},
	{Name: "two roots in one repo", Commits: []string{"one"}, OtherCommits: []string{"one"}, Worktree: true, Root: "a", OtherRoot: "a/b", Want: TwoProjects},
	{Name: "two repos", Commits: []string{"one"}, OtherCommits: []string{"two"}, Want: TwoProjects},
	{Name: "two root commits in two clones", Commits: []string{"one", "two"}, OtherCommits: []string{"one", "two"}, Clone: true, Want: SameProject},
	{Name: "two root commits, merged in either order", Commits: []string{"one", "two"}, OtherCommits: []string{"two", "one"}, Want: SameProject},
	{Name: "one of two root commits", Commits: []string{"one", "two"}, OtherCommits: []string{"one"}, Want: TwoProjects},
	{Name: "no commit", Want: NoProject},
	{Name: "no repo", NoRepo: true, Want: NoProject},
}

// Check asks one for the project of Root below top, and other for that of
// OtherRoot below otherTop, and tells names that do not say Want.
func (r ProjectRow) Check(one vcs.VCS, top string, other vcs.VCS, otherTop string) error {
	a := one.Project(filepath.Join(top, filepath.FromSlash(r.Root)))
	b := other.Project(filepath.Join(otherTop, filepath.FromSlash(r.OtherRoot)))
	ok := false
	switch r.Want {
	case SameProject:
		ok = a != "" && a == b
	case TwoProjects:
		ok = a != "" && b != "" && a != b
	case NoProject:
		ok = a == "" && b == ""
	}
	if !ok {
		return fmt.Errorf("Project(%q) = %q, Project(%q) = %q; want %d (0 the same, 1 two, 2 none)", r.Root, a, r.OtherRoot, b, r.Want)
	}
	return nil
}
