package vcstest

import (
	"testing"

	"github.com/s0enke/todd/internal/vcs"
)

// The in-memory adapter gives each Project row git's answer (#2079).
func TestProjectContract(t *testing.T) {
	for _, r := range ProjectRows {
		t.Run(r.Name, func(t *testing.T) {
			one := Memory{T: t, Top: "/one", RootIDs: r.Commits, NoRepo: r.NoRepo}
			other := Memory{T: t, Top: "/other", RootIDs: r.OtherCommits, NoRepo: r.NoRepo}
			if err := r.Check(one, "/one", other, "/other"); err != nil {
				t.Error(err)
			}
		})
	}
}

// projectAt answers Project with its name of a root; it is asked no other
// question.
type projectAt struct {
	vcs.VCS
	at map[string]string
}

func (p projectAt) Project(root string) string { return p.at[root] }

// A Project row's Check asks each adapter for its own root and tells names
// that are not the same, not two, or not none, as the row wants (#2079).
func TestProjectCheckTellsAWrongAnswer(t *testing.T) {
	one := projectAt{at: map[string]string{"/one/a": "p", "/one/b": "q"}}
	other := projectAt{at: map[string]string{"/other/a": "p", "/other/b": "q"}}
	for _, r := range []struct {
		name  string
		row   ProjectRow
		right bool
	}{
		{"one name, wanted", ProjectRow{Root: "a", OtherRoot: "a", Want: SameProject}, true},
		{"two names, wanted", ProjectRow{Root: "a", OtherRoot: "b", Want: TwoProjects}, true},
		{"no name, wanted", ProjectRow{Root: "c", OtherRoot: "c", Want: NoProject}, true},
		{"two names for one project", ProjectRow{Root: "a", OtherRoot: "b", Want: SameProject}, false},
		{"no name for one project", ProjectRow{Root: "c", OtherRoot: "c", Want: SameProject}, false},
		{"one name for two projects", ProjectRow{Root: "a", OtherRoot: "a", Want: TwoProjects}, false},
		{"no first name of two", ProjectRow{Root: "c", OtherRoot: "a", Want: TwoProjects}, false},
		{"no second name of two", ProjectRow{Root: "a", OtherRoot: "c", Want: TwoProjects}, false},
		{"a first name for none", ProjectRow{Root: "a", OtherRoot: "c", Want: NoProject}, false},
		{"a second name for none", ProjectRow{Root: "c", OtherRoot: "a", Want: NoProject}, false},
	} {
		if err := r.row.Check(one, "/one", other, "/other"); (err == nil) != r.right {
			t.Errorf("%s: Check gives %v", r.name, err)
		}
	}
}
