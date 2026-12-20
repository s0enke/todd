package weakened

import (
	"testing"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// A kept test that failed before the edit and passes after it caught no
// mutant before (Q71, #352): nothing is touched or lost, as for a deleted
// test that failed before.
func TestOfKeptTestFailedBefore(t *testing.T) {
	root, log := toyProject(t)
	k := toyCanned{
		before: toyCoverage(toyUnit("test_add", true, toyLines(1, 3)), toyUnit("test_sub", false, toyLines(4, 6))),
		after:  toyCoverage(toyUnit("test_add", false, toyLines(1, 3)), toyUnit("test_sub", true, toyLines(4, 6))),
		list:   toyListed(toyAdd, toySub),
		catch:  map[string]string{"test_add": toyAddLine},
		log:    log,
	}

	touched, lost, problem := Of(k, config(), root, "calc_test.toy", toyWeakAdd, judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{{toyPkg, "test_add"}: true}})

	if len(touched) != 0 || len(lost) != 0 || problem != "" {
		t.Errorf("got %v %v %q; want nothing touched or lost", touched, ids(lost), problem)
	}
}
