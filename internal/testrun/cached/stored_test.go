package cached

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/savedby"
	"github.com/s0enke/todd/internal/testrun"
)

// A unit asked beside the map does not run if it has a stored pass for the
// tree and a fresh entry in the kept map (#1476): its result is that pass,
// with the lines of the tree asked. A stale or failed entry, none, a stored
// failure and no stored result each leave it to the run, as does another
// unit of the run that runs it anyway. Every result is given once. A hit
// logs one line, as the plain run's (#698).
func TestMapsTakesStoredPassesOfFreshUnits(t *testing.T) {
	moved := calc(3, "sub", "add", "old") // two lines above: nothing stale
	elsewhere := calc(3, "sub", "add", "old")
	elsewhere.Environment = "another" // than the kept map's
	unit := func(pkg, test string) lang.Unit { return lang.Unit{Package: pkg, Test: test} }
	add, sub, div := unit("p", "TestAdd"), unit("p", "TestSub"), unit("p", "TestDiv")
	pass := func(units ...lang.Unit) map[lang.UnitID]bool {
		stored := map[lang.UnitID]bool{}
		for _, u := range units {
			stored[lang.UnitID{u.Package, u.Test}] = true
		}
		return stored
	}
	failedDiv := ran("TestDiv", 9)
	failedDiv.Failed = true
	for _, c := range []struct {
		name   string
		now    covermap.Tree
		kept   []lang.Unit
		also   []lang.Unit
		all    bool
		stored map[lang.UnitID]bool
		run    []lang.Unit // what a run gives
		asked  []string
		ran    []string
		hit    []string
	}{
		{"each stored", moved, wasMap.Units, []lang.Unit{add, div}, false, pass(add, div), nil,
			nil,
			[]string{"p.TestAdd:3", "p.TestDiv:11"},
			[]string{"store hit [store tests hits 2 runs 0]"}},
		{"asked twice", moved, wasMap.Units, []lang.Unit{add, add}, false, pass(add), nil,
			nil,
			[]string{"p.TestAdd:3"},
			[]string{"store hit [store tests hits 1 runs 0]"}},
		{"one not stored", moved, wasMap.Units, []lang.Unit{add, div}, false, pass(add), []lang.Unit{ran("TestDiv", 11)},
			[]string{"/root map[f:set] [p.TestDiv]"},
			[]string{"p.TestDiv:11", "p.TestAdd:3"},
			[]string{"store hit [store tests hits 1 runs 1]"}},
		{"the run gives the stored one too", moved, wasMap.Units, []lang.Unit{add, div}, false, pass(add), []lang.Unit{ran("TestAdd", 3), ran("TestDiv", 11)},
			[]string{"/root map[f:set] [p.TestDiv]"},
			[]string{"p.TestAdd:3", "p.TestDiv:11"},
			[]string{"store hit [store tests hits 1 runs 1]"}},
		{"a stale entry", calc(3, "sub2", "add", "old"), wasMap.Units, []lang.Unit{sub}, false, pass(sub), []lang.Unit{ran("TestSub", 7)},
			[]string{"/root map[f:set] [p.TestSub p.TestSub:5]"},
			[]string{"p.TestSub:7"},
			nil},
		{"another entry stale", calc(3, "sub2", "add", "old"), wasMap.Units, []lang.Unit{add}, false, pass(add), []lang.Unit{ran("TestSub", 7)},
			[]string{"/root map[f:set] [p.TestSub:5]"},
			[]string{"p.TestSub:7", "p.TestAdd:3"},
			[]string{"store hit [store tests hits 1 runs 0]"}},
		{"its package stale", calc(3, "sub", "add", "new"), wasMap.Units, []lang.Unit{unit("q", "TestOld")}, false, pass(oldQ), []lang.Unit{oldQ},
			[]string{"/root map[f:set] [q.TestOld q.]"},
			[]string{"q.TestOld"},
			nil},
		{"its package asked whole", moved, wasMap.Units, []lang.Unit{unit("p", ""), add}, false, pass(add), []lang.Unit{ran("TestAdd", 3)},
			[]string{"/root map[f:set] [p. p.TestAdd]"},
			[]string{"p.TestAdd:3"},
			nil},
		{"a failed entry", moved, []lang.Unit{ran("TestAdd", 1), failedDiv}, []lang.Unit{div}, false, pass(div), []lang.Unit{ran("TestDiv", 11)},
			[]string{"/root map[f:set] [p.TestDiv]"},
			[]string{"p.TestDiv:11"},
			nil},
		{"no entry", moved, []lang.Unit{ran("TestAdd", 1)}, []lang.Unit{div}, false, pass(div), []lang.Unit{ran("TestDiv", 11)},
			[]string{"/root map[f:set] [p.TestDiv]"},
			[]string{"p.TestDiv:11"},
			nil},
		{"a stored failure", moved, wasMap.Units, []lang.Unit{div}, false, map[lang.UnitID]bool{{"p", "TestDiv"}: false}, []lang.Unit{ran("TestDiv", 11)},
			[]string{"/root map[f:set] [p.TestDiv]"},
			[]string{"p.TestDiv:11"},
			nil},
		{"every entry stale", elsewhere, wasMap.Units, []lang.Unit{add}, false, pass(add), []lang.Unit{ran("TestAdd", 3), ran("TestDiv", 11)},
			[]string{"/root map[f:set] every"},
			[]string{"p.TestAdd:3", "p.TestDiv:11"},
			nil},
		{"every unit asked", moved, wasMap.Units, []lang.Unit{add}, true, pass(add), []lang.Unit{ran("TestAdd", 3), ran("TestDiv", 11)},
			[]string{"/root map[f:set] every"},
			[]string{"p.TestAdd:3", "p.TestDiv:11"},
			nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			run := &cannedRun{a: testrun.MapA{Map: lang.CoverageMap{Units: c.run, Packages: packages}, Ran: c.run}}
			store := &mapList{kept: []covermap.Taken{{Tree: was, Map: lang.CoverageMap{Units: c.kept, Packages: packages}}}}
			m, lines := asking(c.now, run, store)
			m.Take = func(q testrun.MapQ, units []lang.Unit) (map[lang.UnitID]bool, map[lang.UnitID]savedby.Clone) {
				known := map[lang.UnitID]bool{}
				for _, u := range units {
					id := lang.UnitID{u.Package, u.Test}
					if passed, ok := c.stored[id]; ok && q.Root == "/root" && q.Files["f"] == "set" {
						known[id] = passed
					}
				}
				return known, nil
			}

			a := m.Map(testrun.MapQ{Root: "/root", Files: map[string]string{"f": "set"}, Also: c.also, All: c.all})

			if got := names(a.Ran); a.Problem != "" || !slices.Equal(got, c.ran) {
				t.Errorf("results of %v, problem %q; want %v", got, a.Problem, c.ran)
			}
			if !slices.Equal(run.asked, c.asked) {
				t.Errorf("ran %q, want %q", run.asked, c.asked)
			}
			for _, name := range c.ran {
				if !slices.Contains(names(a.Map.Units), name) {
					t.Errorf("map %v, want %s in it", names(a.Map.Units), name)
				}
			}
			hit := slices.DeleteFunc(slices.Clone(*lines), func(l string) bool { return l[:len("store hit")] != "store hit" })
			if !slices.Equal(hit, c.hit) {
				t.Errorf("logged %q, want the hit %q", *lines, c.hit)
			}
		})
	}
}
