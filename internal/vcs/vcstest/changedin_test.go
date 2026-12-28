package vcstest

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// The in-memory adapter gives each ChangedIn row git's answer (#978).
func TestChangedInContract(t *testing.T) {
	for _, r := range ChangedInRows {
		t.Run(r.Name, func(t *testing.T) {
			m, revs := r.State.Memory(t, "/repo")
			if err := r.Check(m, "/repo", revs); err != nil {
				t.Error(err)
			}
		})
	}
}

// The in-memory adapter tells a file that is not in the dir from an empty
// one, and cannot tell the changes in a dir that is not there (#978).
func TestMemoryChangedInTellsGoneFromEmpty(t *testing.T) {
	m, revs := State{Tracked: []string{"e.go", "gone.go"}, Content: map[string]string{"e.go": "", "gone.go": ""}}.Memory(t, "/repo")
	dir := t.TempDir()
	if err := write(dir, map[string]string{"e.go": ""}); err != nil {
		t.Fatal(err)
	}

	if got, err := m.ChangedIn("/repo", revs.Head, revs.Head, dir); err != nil || !slices.Equal(got, []string{"gone.go"}) {
		t.Errorf("ChangedIn = %q, %v; want gone.go", got, err)
	}
	if got, err := m.ChangedIn("/repo", revs.Head, revs.Head, filepath.Join(dir, "none")); err == nil {
		t.Errorf("a dir that is not there: %q, and it says it can tell", got)
	}
}

// listsIn writes a tree as writesAt does, and answers ChangedIn with every
// file below the dir it is given, at a question "root@base..tree" it knows.
type listsIn struct {
	writesAt
	knows map[string]bool
}

func (l listsIn) ChangedIn(root, base, tree, dir string) ([]string, error) {
	files := slices.Sorted(maps.Keys(filesIn(dir)))
	slices.Reverse(files)
	return files, unless(l.knows[root+"@"+base+".."+tree])
}

// A ChangedIn row's Check asks the row's root, base and tree in a dir with
// the tree's files and those beside them, takes the paths in any order, and
// removes the dir. It tells an answer that is not the row's, a dir it cannot
// make or fill, and revs without an id of its commits (#978).
func TestChangedInCheckTellsAWrongAnswer(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	files := map[string]string{"a.go": "x\n", "sub/b.go": "y\n"}
	v := listsIn{
		writesAt: writesAt{files: map[string]map[string]string{"/repo/sub@c1": files, "/repo/sub@": files, "/repo@c1": files}, below: "sub", msg: "no tree"},
		knows:    map[string]bool{"/repo/sub@c0..c1": true, "/repo/sub@..c1": true, "/repo/sub@c0..": true},
	}
	revs := Revs{Head: "c1", Earlier: "c0"}
	beside := map[string]string{"c.go": "z\n", "sub/d.go": "z\n"}
	right := ChangedInRow{Root: "sub", Base: EarlierRev, Tree: HeadRev, Beside: beside, Want: []string{"b.go", "d.go"}}
	for _, r := range []ChangedInRow{
		right,
		{Root: "sub", Base: NoRev, Tree: HeadRev, Want: []string{"b.go"}, Fails: true},
		{Root: "sub", Base: EarlierRev, Tree: NoRev, Fails: true},
	} {
		if err := r.Check(v, "/repo", revs); err != nil {
			t.Errorf("Check of a right answer (%+v): %v", r, err)
		}
	}
	for name, r := range map[string]ChangedInRow{
		"a file more":       {Root: "sub", Base: EarlierRev, Tree: HeadRev, Beside: beside, Want: []string{"b.go"}},
		"no failure":        {Root: "sub", Base: EarlierRev, Tree: HeadRev, Beside: beside, Want: right.Want, Fails: true},
		"an extra failure":  {Root: "sub", Base: NoRev, Tree: HeadRev, Want: []string{"b.go"}},
		"another root":      {Base: EarlierRev, Tree: HeadRev, Beside: beside, Want: right.Want},
		"no tree's files":   {Root: "sub", Base: HeadRev, Tree: EarlierRev, Fails: true},
		"no way to fill it": {Root: "sub", Base: EarlierRev, Tree: HeadRev, Beside: map[string]string{"a.go/c.go": ""}, Want: []string{"b.go"}},
	} {
		if err := r.Check(v, "/repo", revs); err == nil {
			t.Errorf("Check of a wrong answer (%s): no error", name)
		}
	}
	if left, _ := os.ReadDir(os.TempDir()); len(left) != 0 {
		t.Errorf("Check leaves %d dirs", len(left))
	}
	for _, ids := range []Revs{{Head: "c1"}, {Earlier: "c0"}} {
		if err := right.Check(v, "/repo", ids); err == nil {
			t.Errorf("Check with the ids %+v only: no error", ids)
		}
	}
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "gone"))
	unknown := ChangedInRow{Root: "sub", Base: EarlierRev, Tree: NoRev, Fails: true}
	if err := unknown.Check(v, "/repo", revs); err == nil {
		t.Error("Check with no dir to write to: no error")
	}
}
