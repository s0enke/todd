package vcstest

import (
	"testing"

	"github.com/s0enke/todd/internal/vcs"
)

// The in-memory adapter gives each ChangedBetween row git's answer (#978).
func TestChangedBetweenContract(t *testing.T) {
	for _, r := range ChangedBetweenRows {
		t.Run(r.Name, func(t *testing.T) {
			m, revs := r.State.Memory(t, "/repo")
			if err := r.Check(m, "/repo", revs); err != nil {
				t.Error(err)
			}
		})
	}
}

// betweenAt answers ChangedBetween with its paths of "root@from..to", and
// false for any other question.
type betweenAt struct {
	vcs.VCS
	paths map[string][]string
}

func (b betweenAt) ChangedBetween(root, from, to string) ([]string, bool) {
	names, ok := b.paths[root+"@"+from+".."+to]
	return names, ok
}

// A ChangedBetween row's Check asks the row's root and trees, takes the
// paths in any order, and tells an answer that is not the row's, and revs
// without an id of its commits (#978).
func TestChangedBetweenCheckTellsAWrongAnswer(t *testing.T) {
	v := betweenAt{paths: map[string][]string{"/repo/sub@c0..c1": {"b.go", "a.go"}, "/repo/sub@..c1": {"a.go"}, "/repo/sub@c0..": {"a.go"}}}
	revs := Revs{Head: "c1", Earlier: "c0"}
	want := []string{"a.go", "b.go"}
	for _, r := range []ChangedBetweenRow{
		{Root: "sub", From: EarlierRev, To: HeadRev, Want: want},
		{Root: "sub", From: HeadRev, To: EarlierRev, Fails: true},
	} {
		if err := r.Check(v, "/repo", revs); err != nil {
			t.Errorf("Check of a right answer (%+v): %v", r, err)
		}
	}
	for _, r := range []ChangedBetweenRow{
		{Root: "sub", From: EarlierRev, To: HeadRev, Want: []string{"a.go"}},
		{Root: "sub", From: EarlierRev, To: HeadRev, Want: want, Fails: true},
		{From: EarlierRev, To: HeadRev, Want: want},
		{Root: "sub", From: HeadRev, To: EarlierRev},
	} {
		if err := r.Check(v, "/repo", revs); err == nil {
			t.Errorf("Check of a wrong answer (%+v): no error", r)
		}
	}
	for _, ids := range []Revs{{Head: "c1"}, {Earlier: "c0"}} {
		r := ChangedBetweenRow{Root: "sub", From: EarlierRev, To: HeadRev, Want: []string{"a.go"}}
		if err := r.Check(v, "/repo", ids); err == nil {
			t.Errorf("Check with the ids %+v only: no error", ids)
		}
	}
}
