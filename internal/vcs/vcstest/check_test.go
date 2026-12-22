package vcstest

import (
	"testing"

	"github.com/s0enke/todd/internal/vcs"
)

// none answers no file for IgnoredBy; it is asked no other question.
type none struct{ vcs.VCS }

func (none) IgnoredBy(root, patterns string) map[string]bool { return nil }

// Check tells an adapter's answer that is not the row's from one that is.
func TestCheckTellsAWrongAnswer(t *testing.T) {
	r := Row{Name: "one", Root: "sub", Patterns: "a.go\n", Want: map[string]bool{"a.go": true}}
	if err := r.Check(none{}, "/repo"); err == nil {
		t.Error("Check of a wrong answer: no error")
	}
	if err := (Row{Name: "none", Patterns: "a.go\n"}).Check(none{}, "/repo"); err != nil {
		t.Errorf("Check of a right answer: %v", err)
	}
}

// headAt answers Head with its commit of a root; it is asked no other
// question.
type headAt struct {
	vcs.VCS
	at map[string]string
}

func (h headAt) Head(root string) string { return h.at[root] }

// A Head row's Check asks the row's root and tells an answer that is not
// the adapter's id of the row's commit (#1668).
func TestHeadCheckTellsAWrongAnswer(t *testing.T) {
	v := headAt{at: map[string]string{"/repo/sub": "c1"}}
	revs := Revs{Head: "c1", Earlier: "c0"}
	if err := (HeadRow{Name: "right", Root: "sub", Want: HeadRev}).Check(v, "/repo", revs); err != nil {
		t.Errorf("Check of a right answer: %v", err)
	}
	for _, r := range []HeadRow{
		{Name: "the earlier commit", Root: "sub", Want: EarlierRev},
		{Name: "no commit", Root: "sub", Want: NoRev},
		{Name: "another root", Want: HeadRev},
	} {
		if err := r.Check(v, "/repo", revs); err == nil {
			t.Errorf("Check of a wrong answer (%s): no error", r.Name)
		}
	}
	if err := (HeadRow{Name: "no id", Root: "other", Want: HeadRev}).Check(v, "/repo", Revs{}); err == nil {
		t.Error("Check with no id of the row's commit: no error")
	}
}
