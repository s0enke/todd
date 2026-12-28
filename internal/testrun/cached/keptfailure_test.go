package cached

import (
	"reflect"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun"
)

// rerun gives the results of units, whatever it is asked for, and keeps the
// names of the units each run was asked for.
type rerun struct {
	units []lang.Unit
	asked [][]string
}

func (r *rerun) Units(_ string, _ map[string]string, only []lang.Unit) testrun.MapA {
	r.asked = append(r.asked, names(only))
	return testrun.MapA{Map: lang.CoverageMap{Units: r.units, Packages: packages}, Ran: r.units}
}

// A question of a tree that todd has not run also asks for the units that
// failed in the kept map, in the one run of the stale units: their failure is
// of another tree. The run's result takes its place, and without one the unit
// leaves the map. Any other question asks for the stale units only (#2095).
func TestMapsAsksForTheKeptFailuresOfAnUnseenTree(t *testing.T) {
	failed := func(u lang.Unit) lang.Unit {
		u.Failed = true
		return u
	}
	before := lang.CoverageMap{Units: []lang.Unit{ran("TestAdd", 1), ran("TestSub", 5), failed(ran("TestDiv", 9))}, Packages: packages}
	moved := calc(3, "sub", "add", "old") // two lines above: nothing stale
	for _, c := range []struct {
		name   string
		now    covcache.Tree
		unseen bool
		gives  []lang.Unit
		asked  [][]string
		units  []string
		failed bool
	}{
		{"it passes now", moved, true, []lang.Unit{ran("TestDiv", 11)},
			[][]string{{"p.TestDiv:9"}}, []string{"p.TestAdd:3", "p.TestSub:7", "p.TestDiv:11"}, false},
		{"it still fails", moved, true, []lang.Unit{failed(ran("TestDiv", 11))},
			[][]string{{"p.TestDiv:9"}}, []string{"p.TestAdd:3", "p.TestSub:7", "p.TestDiv:11"}, true},
		{"it has no result", moved, true, nil,
			[][]string{{"p.TestDiv:9"}}, []string{"p.TestAdd:3", "p.TestSub:7"}, false},
		{"beside a stale unit", calc(3, "sub2", "add", "old"), true, []lang.Unit{ran("TestSub", 7), ran("TestDiv", 11)},
			[][]string{{"p.TestSub:5", "p.TestDiv:9"}}, []string{"p.TestAdd:3", "p.TestSub:7", "p.TestDiv:11"}, false},
		{"not a start", moved, false, nil,
			nil, []string{"p.TestAdd:3", "p.TestSub:7", "p.TestDiv:11"}, true},
		{"not a start, beside a stale unit", calc(3, "sub2", "add", "old"), false, []lang.Unit{ran("TestSub", 7)},
			[][]string{{"p.TestSub:5"}}, []string{"p.TestAdd:3", "p.TestDiv:11", "p.TestSub:7"}, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			run := &rerun{units: c.gives}
			m, _ := asking(c.now, run, &mapList{kept: []covcache.Cache{{Tree: was, Map: before}}})

			a := m.Map(testrun.MapQ{Root: "/root", Files: map[string]string{"f": "set"}, Unseen: c.unseen})

			if !reflect.DeepEqual(run.asked, c.asked) {
				t.Errorf("asked for %q, want %q", run.asked, c.asked)
			}
			if got := names(a.Map.Units); a.Problem != "" || !slices.Equal(got, c.units) || covcache.Green(a.Map) == c.failed {
				t.Errorf("map %+v, problem %q; want units %q, a failure: %v", a.Map.Units, a.Problem, c.units, c.failed)
			}
		})
	}
}
