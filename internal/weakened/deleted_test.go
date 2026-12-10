package weakened

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// allLogged is toyCanned whose run of all tests logs "all" and prints
// nothing.
type allLogged struct{ toyCanned }

func (k allLogged) TestCommand(time.Duration) []string {
	return []string{"sh", "-c", `echo all >> "$1"`, "sh", k.log}
}

// A deleted test's catch is lost when the tests that still run its line
// miss the mutant: with no changed test left to run first, they meet it at
// once. No run of all tests stands in for the changed ones.
func TestOfDeletedTestOthersMiss(t *testing.T) {
	root, log := toyProject(t)
	k := allLogged{toyCanned{
		before: toyCoverage(toyUnit("test_add", false, toyLines(1, 3)), toyUnit("test_sub", false, toyLines(4, 6))),
		after:  toyCoverage(toyUnit("test_sub", false, toyLines(1, 6))),
		list:   toyListed(toyAdd, toySub),
		catch:  map[string]string{"test_add": toyAddLine},
		log:    log,
	}}

	touched, lost, problem := Of(k, config(), root, "calc_test.toy", toyNoAdd, judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{{toyPkg, "test_sub"}: true}})

	if ran := runs(t, log); !slices.Equal(touched, []string{"test_add"}) || !slices.Equal(ids(lost), []string{toyAdd.ID}) || problem != "" || slices.Contains(ran, "all") {
		t.Errorf("got %v %v %q, runs %v; want test_add touched, add lost, no run of all tests", touched, ids(lost), problem, ran)
	}
}

// A deleted test that failed before caught nothing, even if a test of its
// name passed in another package.
func TestOfDeletedTestFailedBeforeHere(t *testing.T) {
	root, log := toyProject(t)
	elsewhere := lang.Unit{Package: "other", Test: "test_add", Ran: []lang.Block{toyLines(1, 3)}}
	k := toyCanned{before: toyCoverage(toyUnit("test_add", true, toyLines(1, 3)), elsewhere), list: toyListed(toyAdd, toySub), log: log}

	touched, lost, problem := Of(k, config(), root, "calc_test.toy", toyNoAdd, judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{{toyPkg, "test_sub"}: true}})

	if len(touched) != 0 || len(lost) != 0 || problem != "" {
		t.Errorf("got %v %v %q; want nothing touched or lost", touched, ids(lost), problem)
	}
}
