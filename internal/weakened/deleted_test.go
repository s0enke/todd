package weakened

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// allLogged is canned whose run of all tests logs "all" and prints
// nothing.
type allLogged struct{ canned }

func (k allLogged) TestCommand(time.Duration) []string {
	return []string{"sh", "-c", `echo all >> "$1"`, "sh", k.log}
}

// A deleted test's catch is lost when the tests that still run its line
// miss the mutant: with no changed test left to run first, they meet it at
// once. No run of all tests stands in for the changed ones.
func TestOfDeletedTestOthersMiss(t *testing.T) {
	root, log := project(t)
	k := allLogged{canned{
		before: coverage(t, unit("TestAdd", false, lines(3, 5)), unit("TestSub", false, lines(7, 9))),
		after:  coverage(t, unit("TestSub", false, lines(3, 9))),
		list:   listed(t, add, sub),
		catch:  map[string]string{"TestAdd": "a * b"},
		log:    log,
	}}

	touched, lost, problem := Of(k, config(), root, "calc_test.go", noAdd, judge.State{Result: lang.Red, Units: map[[2]string]bool{{pkg, "TestSub"}: true}})

	if ran := runs(t, log); !slices.Equal(touched, []string{"TestAdd"}) || !slices.Equal(ids(lost), []string{"add"}) || problem != "" || slices.Contains(ran, "all") {
		t.Errorf("got %v %v %q, runs %v; want TestAdd touched, add lost, no run of all tests", touched, ids(lost), problem, ran)
	}
}

// A deleted test that failed before caught nothing, even if a test of its
// name passed in another package.
func TestOfDeletedTestFailedBeforeHere(t *testing.T) {
	root, log := project(t)
	elsewhere := lang.Unit{Package: pkg + "/other", Test: "TestAdd", Ran: []lang.Block{lines(3, 5)}}
	k := canned{before: coverage(t, unit("TestAdd", true, lines(3, 5)), elsewhere), list: listed(t, add, sub), log: log}

	touched, lost, problem := Of(k, config(), root, "calc_test.go", noAdd, judge.State{Result: lang.Red, Units: map[[2]string]bool{{pkg, "TestSub"}: true}})

	if len(touched) != 0 || len(lost) != 0 || problem != "" {
		t.Errorf("got %v %v %q; want nothing touched or lost", touched, ids(lost), problem)
	}
}
