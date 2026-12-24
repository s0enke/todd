package cached

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun"
)

// timesAsked keeps the time each unit it is asked for has, and runs none.
type timesAsked map[string]time.Duration

func (r timesAsked) Units(_ string, _ map[string]string, only []lang.Unit) testrun.MapA {
	for _, u := range only {
		r[u.Test] = u.Elapsed
	}
	return testrun.MapA{Map: lang.CoverageMap{Packages: packages}}
}

// A unit runs with the time of the kept map, from which its limit comes
// (#1458): the asker's may be of an older map. A test with data sets has the
// sum of theirs, none if one has none. One the kept map lacks keeps the
// asker's time, and a package asked for whole has none.
func TestMapsRunsUnitsWithTheKeptTimes(t *testing.T) {
	unit := func(pkg, test string, wall time.Duration) lang.Unit {
		return lang.Unit{Package: pkg, Test: test, Elapsed: wall}
	}
	store := &mapList{kept: []covcache.Cache{{Tree: was, Map: lang.CoverageMap{Packages: packages, Units: []lang.Unit{
		unit("p", "TestAdd", 12*time.Second),
		unit("p", "TestTable/a", 2*time.Second),
		unit("p", "TestTable/b", 3*time.Second),
		unit("p", "TestMixed/a", 0),
		unit("p", "TestMixed/b", 3*time.Second),
		unit("q", "TestOld", 4*time.Second),
	}}}}}
	run := timesAsked{}
	m, _ := asking(was, run, store)

	m.Map(testrun.MapQ{Root: "/root", Files: map[string]string{"f": "set"}, Also: []lang.Unit{
		unit("q", "", 0),
		unit("p", "TestNew", 6*time.Second),
		unit("p", "TestAdd", time.Second),
		unit("p", "TestTable", 0),
		unit("p", "TestMixed", 7*time.Second),
	}})

	want := timesAsked{"TestAdd": 12 * time.Second, "TestTable": 5 * time.Second, "TestMixed": 0, "TestNew": 6 * time.Second, "": 0}
	for test, wall := range want {
		if got, ok := run[test]; !ok || got != wall {
			t.Errorf("%q ran (%v) with time %v, want %v", test, ok, got, wall)
		}
	}
}
