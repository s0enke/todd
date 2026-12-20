package weakened

import (
	"testing"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// A test the map holds as its data sets failed before when one of them
// did (#352): by top-level test, it caught no mutant. Its passing rows are
// judged at the next green (#1579); a row alone is #1536.
func TestOfKeptTestWithAFailedDataSet(t *testing.T) {
	root, log := toyProject(t)
	k := toyCanned{
		before: toyCoverage(toyUnit("test_add/a", false, toyLines(1, 3)), toyUnit("test_add/b", true, toyLines(1, 3)), toyUnit("test_sub", false, toyLines(4, 6))),
		after:  toyCoverage(toyUnit("test_add/a", false, toyLines(1, 3)), toyUnit("test_add/b", false, toyLines(1, 3)), toyUnit("test_sub", true, toyLines(4, 6))),
		list:   toyListed(toyAdd, toySub),
		catch:  map[string]string{"test_add": toyAddLine},
		log:    log,
	}

	touched, lost, problem := Of(k, config(), root, "calc_test.toy", toyWeakAdd, judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{{toyPkg, "test_add"}: true}})

	if len(touched) != 0 || len(lost) != 0 || problem != "" {
		t.Errorf("got %v %v %q; want nothing touched or lost", touched, ids(lost), problem)
	}
}
