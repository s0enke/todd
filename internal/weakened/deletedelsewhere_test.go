package weakened

import (
	"testing"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// A deleted test that did not run in its package caught nothing there,
// though a test of its name passed in another package and other tests of
// its package passed (#352).
func TestOfDeletedTestRanOnlyElsewhere(t *testing.T) {
	root, log := toyProject(t)
	elsewhere := lang.Unit{Package: "other", Test: "test_add", Ran: []lang.Block{toyLines(1, 3)}}
	k := toyCanned{before: toyCoverage(toyUnit("test_sub", false, toyLines(4, 6)), elsewhere), list: toyListed(toyAdd, toySub), log: log}

	touched, lost, problem := Of(k, config(), root, "calc_test.toy", toyNoAdd, judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{{toyPkg, "test_sub"}: true}})

	if len(touched) != 0 || len(lost) != 0 || problem != "" {
		t.Errorf("got %v %v %q; want nothing touched or lost", touched, ids(lost), problem)
	}
}
