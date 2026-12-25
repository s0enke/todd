package check

import (
	"testing"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// committedOr turns a deny of a code file's HEAD content into the allow
// committed-content whose reason keeps the deny's cause and reason
// (#1575, roborev 1774).
func TestCommittedOrKeepsWhatTheCheckSaid(t *testing.T) {
	tests := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	root := t.TempDir()
	port, _ := vcstest.State{Tracked: []string{"calc.toy", "calc_test.toy"}, Content: map[string]string{"calc_test.toy": tests}}.Memory(t, root)

	got := committedOr(port, toy.Toy{}, judge.Denied("test-passes", "x"), root, "calc_test.toy", tests)

	want := judge.Verdict{Verdict: "allow", Cause: "committed-content", Reason: "the check said test-passes: x; the last green did not move"}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// A file HEAD lacks has no content there: an empty one is not HEAD's, so
// the deny stays (roborev 4024).
func TestCommittedOrKeepsTheDenyOfAnEmptyNewFile(t *testing.T) {
	root := t.TempDir()
	port, _ := vcstest.State{Tracked: []string{"calc.toy"}}.Memory(t, root)
	v := judge.Denied("test-passes", "x")

	if got := committedOr(port, toy.Toy{}, v, root, "new_test.toy", ""); got != v {
		t.Errorf("got %+v, want %+v", got, v)
	}
}
