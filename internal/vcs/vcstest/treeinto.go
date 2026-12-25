package vcstest

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"

	"github.com/s0enke/todd/internal/vcs"
)

// TreeIntoRow is one TreeInto command about a State, into an empty dir, and
// what git makes of it.
type TreeIntoRow struct {
	Name  string
	State State
	Root  string            // the project root, a slash path from the repo top; "" = the top
	Tree  Rev               // the commit whose tree is asked for; NoRev: a tree the repo does not know
	Want  map[string]string // the files of the dir then, by slash path from it, with their content
	Fails bool              // TreeInto gives an error
}

// TreeIntoRows are the contract rows of TreeInto.
var TreeIntoRows = []TreeIntoRow{
	{Name: "HEAD's files, not the disk's", State: State{Tracked: []string{"a.go", "d/b.go"}, Untracked: []string{"c.go"}, Disk: map[string]string{"a.go": "new\n"}}, Tree: HeadRev, Want: map[string]string{"a.go": "a.go\n", "d/b.go": "d/b.go\n"}},
	{Name: "a file gone on disk", State: State{Tracked: []string{"a.go"}, Gone: []string{"a.go"}}, Tree: HeadRev, Want: map[string]string{"a.go": "a.go\n"}},
	{Name: "the earlier commit", State: State{Tracked: []string{"a.go", "b.go"}, Earlier: map[string]string{"a.go": "a\n", "c.go": "c\n"}}, Tree: EarlierRev, Want: map[string]string{"a.go": "a\n", "c.go": "c\n"}},
	{Name: "a root below the repo top", State: State{Tracked: []string{"a.go", "sub/b.go"}}, Root: "sub", Tree: HeadRev, Want: map[string]string{"a.go": "a.go\n", "sub/b.go": "sub/b.go\n"}},
	{Name: "an unknown tree", State: State{Tracked: []string{"a.go"}}, Tree: NoRev, Fails: true},
	{Name: "outside a repo", State: State{Untracked: []string{"a.go"}, NoRepo: true}, Tree: NoRev, Fails: true},
}

// Check asks v for the tree of Tree, of the project at Root below top, the
// dir of the row's state, in a new dir, and removes that. It tells files
// that are not Want, another dir of root than Root's in it, a failure that
// is not the row's or has no trimmed message, and revs without an id of
// Tree.
func (r TreeIntoRow) Check(v vcs.VCS, top string, revs Revs) error {
	tree, err := revs.asked(r.Tree, "")
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "vcstest-tree-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	at, err := v.TreeInto(filepath.Join(top, filepath.FromSlash(r.Root)), tree, dir)
	if err != nil {
		return failure("TreeInto", r.Fails, err)
	}
	if got := filesIn(dir); r.Fails || !maps.Equal(got, r.Want) {
		return fmt.Errorf("TreeInto(%q, %q) writes %q, want %q, fails %v", r.Root, tree, got, r.Want, r.Fails)
	}
	if want := filepath.Join(dir, filepath.FromSlash(r.Root)); at != want {
		return fmt.Errorf("TreeInto(%q, %q) = %q, want %q", r.Root, tree, at, want)
	}
	return nil
}

// TreeInto writes the files of the commit tree, HeadID (also by the name
// HEAD) or EarlierID, into dir, and gives the dir of root in it. An unknown
// tree is an error.
func (m Memory) TreeInto(root, tree, dir string) (string, error) {
	files, ok := m.at(tree)
	if !ok {
		return "", fmt.Errorf("vcstest: no commit %q", tree)
	}
	rel, _ := filepath.Rel(m.Top, root)
	return filepath.Join(dir, rel), write(dir, files)
}
