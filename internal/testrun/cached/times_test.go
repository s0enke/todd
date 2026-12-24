package cached

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun"
)

// A map time is the time of a passing run (#1458): a unit that fails when it
// runs again keeps the kept map's times, zero (not timed) if that has none.
// One that passes gets its new times.
func TestMapsTimesAreOfPassingRuns(t *testing.T) {
	unit := func(test string, failed bool, wall, cpu time.Duration) lang.Unit {
		u := ran(test, 1)
		u.Failed, u.Elapsed, u.CPU = failed, wall, cpu
		return u
	}
	kept := covcache.Cache{Tree: was, Map: lang.CoverageMap{Packages: packages, Units: []lang.Unit{
		unit("TestAdd", false, 3*time.Second, time.Second),
		unit("TestSub", false, 3*time.Second, time.Second),
	}}}
	rerun := []lang.Unit{
		unit("TestAdd", true, 12*time.Second, time.Millisecond),
		unit("TestSub", false, 5*time.Second, 2*time.Second),
		unit("TestNew", true, time.Millisecond, time.Millisecond),
	}
	store := &mapList{kept: []covcache.Cache{kept}}
	run := &cannedRun{a: testrun.MapA{Map: lang.CoverageMap{Units: slices.Clone(rerun), Packages: packages}, Ran: rerun}} // two arrays: neither stands for the other
	m, _ := asking(was, run, store)

	a := m.Map(testrun.MapQ{Root: "/root", Files: map[string]string{"f": "set"}, Also: []lang.Unit{{Package: "p", Test: "TestAdd"}, {Package: "p", Test: "TestSub"}, {Package: "p", Test: "TestNew"}}})

	want := map[string][2]time.Duration{
		"TestAdd": {3 * time.Second, time.Second},
		"TestSub": {5 * time.Second, 2 * time.Second},
		"TestNew": {},
	}
	for name, units := range map[string][]lang.Unit{"map": a.Map.Units, "results": a.Ran, "kept map": store.kept[0].Map.Units} {
		if len(units) != len(want) {
			t.Errorf("%s: %d units, want %d", name, len(units), len(want))
		}
		for _, u := range units {
			if got := [2]time.Duration{u.Elapsed, u.CPU}; got != want[u.Test] {
				t.Errorf("%s: %s took %v, want %v", name, u.Test, got, want[u.Test])
			}
		}
	}
}
