package vcstest

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/s0enke/todd/internal/vcs"
)

// ChangedInRow is one ChangedIn question about a dir that ReadTree filled
// from a State's commit, and git's answer.
type ChangedInRow struct {
	Name       string
	State      State
	Root       string            // the project root, a slash path from the repo top; "" = the top
	Base, Tree Rev               // the commit asked about, and the one whose files the dir holds; NoRev: a rev the repo does not know
	Beside     map[string]string // the files written into the dir after the tree's, by slash path from its top, with their content
	Want       []string          // ChangedIn's answer, relative to Root, in path order
	Fails      bool              // it answers false
}

// ChangedInRows are the contract rows of ChangedIn.
var ChangedInRows = []ChangedInRow{
	{Name: "a file changed, whatever the project's disk holds", State: State{Tracked: []string{"a.go", "b.go"}, Untracked: []string{"c.go"}, Earlier: map[string]string{"a.go": "a\n", "b.go": "b.go\n"}, Disk: map[string]string{"a.go": "a\n"}}, Base: EarlierRev, Tree: HeadRev, Want: []string{"a.go"}},
	{Name: "an empty file new in the tree", State: State{Tracked: []string{"a.go", "e.go"}, Content: map[string]string{"e.go": ""}, Earlier: map[string]string{"a.go": "a.go\n"}}, Base: EarlierRev, Tree: HeadRev, Want: []string{"e.go"}},
	{Name: "a file gone in the tree", State: State{Tracked: []string{"a.go", "b.go"}, Earlier: map[string]string{"a.go": "a.go\n"}}, Base: HeadRev, Tree: EarlierRev, Want: []string{"b.go"}},
	{Name: "a rename is both names", State: State{Tracked: []string{"b.go"}, Content: map[string]string{"b.go": "x\n"}, Earlier: map[string]string{"a.go": "x\n"}}, Base: EarlierRev, Tree: HeadRev, Want: []string{"a.go", "b.go"}},
	{Name: "a tree's file edited in the dir", State: State{Tracked: []string{"a.go", "b.go"}}, Base: HeadRev, Tree: HeadRev, Beside: map[string]string{"a.go": "new\n"}, Want: []string{"a.go"}},
	{Name: "a file beside the tree's that its ignore file does not name", State: State{Tracked: []string{".gitignore", "a.go"}, Content: map[string]string{".gitignore": "c.go\n"}}, Base: HeadRev, Tree: HeadRev, Beside: map[string]string{"c.go": "c\n", "d.go": "d\n"}, Want: []string{"d.go"}},
	{Name: "files beside the tree's that the repo ignores", State: State{Tracked: []string{"a.go"}, Ignored: []string{"c.go", "v/x.go"}, IgnoredDirs: []string{"v/"}}, Base: HeadRev, Tree: HeadRev, Beside: map[string]string{"c.go": "c\n", "d.go": "d\n", "v/x.go": "x\n"}, Want: []string{"d.go"}},
	{Name: "a root below the repo top", State: State{Tracked: []string{"a.go", "sub/b.go"}, Earlier: map[string]string{"a.go": "a\n", "sub/b.go": "b\n"}}, Root: "sub", Base: EarlierRev, Tree: HeadRev, Beside: map[string]string{"c.go": "c\n", "sub/d.go": "d\n"}, Want: []string{"b.go", "d.go"}},
	{Name: "a file gone in the tree that the dir holds as the base has it", State: State{Tracked: []string{"a.go", "b.go"}, Earlier: map[string]string{"a.go": "a.go\n"}}, Base: HeadRev, Tree: EarlierRev, Beside: map[string]string{"b.go": "b.go\n"}, Want: []string{"b.go"}},
	{Name: "a root the tree has no file of", State: State{Tracked: []string{"a.go"}, Earlier: map[string]string{"a.go": "a.go\n", "sub/b.go": "b\n"}}, Root: "sub", Base: EarlierRev, Tree: HeadRev, Fails: true},
	{Name: "an unknown base", State: State{Tracked: []string{"a.go"}}, Base: NoRev, Tree: HeadRev, Fails: true},
	{Name: "an unknown tree", State: State{Tracked: []string{"a.go"}}, Base: HeadRev, Tree: NoRev, Fails: true},
	{Name: "outside a repo", State: State{Untracked: []string{"a.go"}, NoRepo: true}, Base: NoRev, Tree: NoRev, Fails: true},
}

// Check has v write the row's tree into a new dir, adds the files beside it,
// asks v the row's question about the project at Root below top, the dir of
// the row's state, and removes the dir. It tells an answer that is not the
// row's, in any order, a dir it cannot make or fill, and revs without an id
// of Base or Tree. A tree the repo does not know leaves the dir empty.
func (r ChangedInRow) Check(v vcs.VCS, top string, revs Revs) error {
	base, err := revs.asked(r.Base, "")
	if err != nil {
		return err
	}
	tree, err := revs.asked(r.Tree, "")
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "vcstest-tree-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	root := filepath.Join(top, filepath.FromSlash(r.Root))
	if r.Tree != NoRev {
		if _, err := v.ReadTree(root, tree, dir); err != nil {
			return err
		}
	}
	if err := write(dir, r.Beside); err != nil {
		return err
	}
	got, ok := v.ChangedIn(root, base, tree, filepath.Join(dir, filepath.FromSlash(r.Root)))
	if got = slices.Sorted(slices.Values(got)); !slices.Equal(got, r.Want) || ok == r.Fails {
		return fmt.Errorf("ChangedIn(%q, %q, %q) = %q, %v; want %q, %v", r.Root, base, tree, got, ok, r.Want, !r.Fails)
	}
	return nil
}

// ChangedIn is ListChangedIn with false for an error.
func (m Memory) ChangedIn(root, base, tree, dir string) ([]string, bool) {
	names, err := m.ListChangedIn(root, base, tree, dir)
	return names, err == nil
}

// ListChangedIn are the files that differ between the commit base and dir, the
// dir of root in the files of the commit tree, relative to root: those of
// either commit whose content in dir is not base's, and the files of neither
// that neither the .gitignore at the top of dir's files nor Excluded names.
// It reads dir. An error when dir is not there, or base or tree is not HeadID
// (also by the name HEAD) or EarlierID.
func (m Memory) ListChangedIn(root, base, tree, dir string) ([]string, error) {
	was, okBase := m.at(base)
	staged, okTree := m.at(tree)
	if _, err := os.Stat(dir); err != nil || !okBase || !okTree {
		return nil, fmt.Errorf("vcstest: no commit %q, no commit %q or no dir %s", base, tree, dir)
	}
	up, _ := filepath.Rel(root, m.Top)
	disk := filesIn(filepath.Join(dir, up))
	paths := maps.Clone(was)
	maps.Copy(paths, disk)
	var names []string
	for p := range paths {
		_, tracked := staged[p]
		before, inBase := was[p]
		now, onDisk := disk[p]
		switch {
		case tracked && inBase && onDisk && before == now:
		case !tracked && !inBase && (m.Excludes(disk[".gitignore"], p) || m.excluded(p)):
		default:
			names = append(names, p)
		}
	}
	return m.below(root, names), nil
}

// excluded says p, by path from Top, is in Excluded, or in a dir that is.
func (m Memory) excluded(p string) bool {
	return slices.ContainsFunc(m.Excluded, func(e string) bool {
		return p == e || strings.HasSuffix(e, "/") && strings.HasPrefix(p, e)
	})
}
