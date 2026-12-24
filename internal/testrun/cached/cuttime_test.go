package cached

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun"
)

// hanging is a run in which each unit hangs until its limit cuts it, twice
// its time and 10 s, and asked the time each came with.
type hanging struct{ asked []time.Duration }

func (r *hanging) Units(_ string, _ map[string]string, only []lang.Unit) testrun.MapA {
	units := slices.Clone(only)
	for i, u := range units {
		r.asked = append(r.asked, u.Elapsed)
		units[i].Limit = 2*u.Elapsed + 10*time.Second
		units[i].Failed, units[i].Elapsed, units[i].CPU = true, units[i].Limit, time.Millisecond
	}
	return testrun.MapA{Map: lang.CoverageMap{Units: units, Packages: packages}, Ran: slices.Clone(units)}
}

// A run that its limit cuts raises the unit's time to that limit (#1458), so
// a retry of the same tree, asked with the last green's old time, has a
// longer limit each time and a test that got slower passes in the end. Its
// CPU time stays that of the passing run.
func TestMapsRaisesTheTimeOfACutUnit(t *testing.T) {
	timed := ran("TestAdd", 1)
	timed.Elapsed, timed.CPU = time.Second, 2*time.Second
	store := &mapList{kept: []covcache.Cache{{Tree: was, Map: lang.CoverageMap{Units: []lang.Unit{timed}, Packages: packages}}}}
	run := &hanging{}
	m, _ := asking(calc(1, "sub2", "add", "old"), run, store)
	q := testrun.MapQ{Root: "/root", Files: map[string]string{"f": "set"}, Also: []lang.Unit{timed}}

	m.Map(q)
	m.Map(q)
	a := m.Map(q)

	if want := []time.Duration{time.Second, 12 * time.Second, 34 * time.Second}; !slices.Equal(run.asked, want) {
		t.Errorf("ran with times %v, want %v", run.asked, want)
	}
	for name, units := range map[string][]lang.Unit{"map": a.Map.Units, "results": a.Ran} {
		if len(units) != 1 || units[0].Elapsed != 78*time.Second || units[0].CPU != 2*time.Second {
			t.Errorf("%s: %+v, want one unit of 1m18s and 2s CPU", name, units)
		}
	}
}

// A unit that fails before its limit was not cut: it keeps the time of its
// passing run (#1458).
func TestMapsKeepsTheTimeOfAUnitThatFailsBeforeItsLimit(t *testing.T) {
	timed := ran("TestAdd", 1)
	timed.Elapsed = 3 * time.Second
	failed := timed
	failed.Failed, failed.Elapsed, failed.Limit = true, 15*time.Second, 16*time.Second
	store := &mapList{kept: []covcache.Cache{{Tree: was, Map: lang.CoverageMap{Units: []lang.Unit{timed}, Packages: packages}}}}
	run := &cannedRun{a: testrun.MapA{Map: lang.CoverageMap{Units: []lang.Unit{failed}, Packages: packages}}}
	m, _ := asking(was, run, store)

	a := m.Map(testrun.MapQ{Root: "/root", Files: map[string]string{"f": "set"}, Also: []lang.Unit{timed}})

	if len(a.Map.Units) != 1 || a.Map.Units[0].Elapsed != 3*time.Second {
		t.Errorf("map %+v, want one unit of 3s", a.Map.Units)
	}
}
