package vcstest

import "testing"

// The in-memory adapter has an id of the commits that git has, and of no
// other (#1816).
func TestRevsContract(t *testing.T) {
	for _, r := range RevsRows {
		t.Run(r.Name, func(t *testing.T) {
			_, revs := r.State.Memory(t, "/repo")
			if err := r.Check(revs); err != nil {
				t.Error(err)
			}
		})
	}
}

// A Revs row's Check tells an id of a commit the row lacks, and a commit
// of the row without an id (#1816).
func TestRevsCheckTellsAWrongAnswer(t *testing.T) {
	r := RevsRow{Want: []Rev{HeadRev}}
	if err := r.Check(Revs{Head: "c1"}); err != nil {
		t.Errorf("Check of right ids: %v", err)
	}
	for _, revs := range []Revs{{}, {Head: "c1", Earlier: "c0"}} {
		if err := r.Check(revs); err == nil {
			t.Errorf("Check of the wrong ids %+v: no error", revs)
		}
	}
}
