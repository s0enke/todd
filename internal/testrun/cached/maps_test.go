package cached

import (
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun"
)

func (sizedMaps) Save(string, covermap.Taken) error { return errors.New("sizedMaps keeps no map") }

// cannedRun answers each run of units with a and keeps what was asked.
type cannedRun struct {
	a     testrun.MapA
	asked []string // the files set and the units, "every" for all
}

func (r *cannedRun) Units(root string, files map[string]string, only []lang.Unit) testrun.MapA {
	units := "every"
	if only != nil {
		units = fmt.Sprint(names(only))
	}
	r.asked = append(r.asked, fmt.Sprint(root, " ", files, " ", units))
	return r.a
}

// mapList keeps maps in memory, the latest first. The nearest is that of the
// same files, else the latest.
type mapList struct{ kept, proven []covermap.Taken }

func (s *mapList) Nearest(root string, now covermap.Tree) (covermap.Taken, bool) {
	for _, c := range s.kept {
		if maps.Equal(c.Tree.Files, now.Files) {
			return c, true
		}
	}
	if len(s.kept) == 0 {
		return covermap.Taken{}, false
	}
	return s.kept[0], true
}

func (s *mapList) Save(root string, c covermap.Taken) error {
	s.kept = append([]covermap.Taken{c}, s.kept...)
	return nil
}

func (s *mapList) NearestProven(string, covermap.Tree) []covermap.Taken { return s.proven }

// names are units as package.test, each with the first line it ran.
func names(units []lang.Unit) (out []string) {
	for _, u := range units {
		name := u.Package + "." + u.Test
		if len(u.Ran) > 0 {
			name += fmt.Sprint(":", u.Ran[0].From)
		}
		out = append(out, name)
	}
	return out
}

// ran is a unit of package p that ran calc.go from line from on.
func ran(test string, from int) lang.Unit {
	return lang.Unit{Package: "p", Test: test, Ran: []lang.Block{{File: "p/calc.go", From: from, To: from + 2}}}
}

// calc is a tree with three functions in p, the first at line from, and a
// data file in q.
func calc(from int, sub, testAdd, data string) covermap.Tree {
	return covermap.Tree{
		Files: map[string]string{"p/calc.go": fmt.Sprint(from, sub), "p/calc_test.go": testAdd, "q/data.txt": data},
		Shapes: map[string]lang.Shape{"p/calc.go": {Funcs: map[string]lang.Func{
			"add": {Body: "add", From: from, To: from + 2},
			"sub": {Body: sub, From: from + 4, To: from + 6},
			"div": {Body: "div", From: from + 8, To: from + 10},
		}}},
		Tests: map[string]covermap.TestFile{"p/calc_test.go": {Tests: map[string]string{"TestAdd": testAdd}}},
	}
}

var (
	was      = calc(1, "sub", "add", "old")
	packages = map[string]string{"p": "p", "q": "q"}
	oldQ     = lang.Unit{Package: "q", Test: "TestOld"}
	wasMap   = lang.CoverageMap{Units: []lang.Unit{ran("TestAdd", 1), ran("TestSub", 5), ran("TestDiv", 9), oldQ}, Packages: packages}
)

// asking is the caching adapter over run and store in a test, for a tree
// that scans as now, and the lines it logged, each without its time.
func asking(now covermap.Tree, run Runs, store Store) (m Maps, lines *[]string) {
	lines = &[]string{}
	log := func(msg string, args ...any) {
		if ms, ok := args[1].(int64); args[0] == "ms" && ok && ms >= 0 && ms < 60_000 {
			args = args[2:]
		}
		*lines = append(*lines, fmt.Sprint(msg, " ", args))
	}
	return Maps{
		Inner: run,
		Kept:  store,
		Scan: func(q testrun.MapQ) (Scanned, string) {
			if q.Root != "/root" || q.Files["f"] != "set" {
				return Scanned{}, "scanned another tree"
			}
			return Scanned{Now: now}, ""
		},
		Log:    log,
		Events: lined(log),
	}, lines
}

// The coverage map of a tree is the kept map with the units it leaves stale
// run again, and becomes the latest kept map (#145). Without a kept map
// every unit runs, without a stale one none. Units asked beside the map run
// too (Q91), and with all of them no kept map is read. A proven map that
// leaves fewer stale units is the base (Q140). A run logs one line with what
// made its units stale (#532, #1015).
func TestMapsRunsOnlyWhatTheKeptMapLeaves(t *testing.T) {
	now := calc(3, "sub2", "add2", "new") // two lines above, a body, a test and a data file changed
	moved := calc(3, "sub", "add", "old")
	div := lang.Unit{Package: "p", Test: "TestDiv"}
	every := lang.CoverageMap{Units: []lang.Unit{ran("TestAdd", 3), ran("TestNew", 7)}, Packages: packages}
	kept := covermap.Taken{Tree: was, Map: wasMap}
	proven := covermap.Taken{Tree: calc(3, "sub2", "add", "new"), Map: lang.CoverageMap{Units: []lang.Unit{ran("TestAdd", 3), ran("TestProven", 7)}, Packages: packages}}
	for _, c := range []struct {
		name         string
		now          covermap.Tree
		kept, proven []covermap.Taken
		also         []lang.Unit
		all          bool
		run          []lang.Unit
		asked        []string
		want         []string
		lines        []string
	}{
		{"no kept map", now, nil, nil, nil, false, every.Units,
			[]string{"/root map[f:set] every"},
			[]string{"p.TestAdd:3", "p.TestNew:7"},
			[]string{"coverage map [cached full units 2 total 2 timed_out false]"}},
		{"no stale unit", moved, []covermap.Taken{kept}, nil, nil, false, every.Units,
			nil,
			[]string{"p.TestAdd:3", "p.TestSub:7", "p.TestDiv:11", "q.TestOld"},
			nil},
		{"stale units", now, []covermap.Taken{kept}, nil, nil, false, []lang.Unit{ran("TestAdd", 3), ran("TestSub", 7), {Package: "q", Test: "TestNew"}},
			[]string{"/root map[f:set] [p.TestAdd:1 p.TestSub:5 q.]"},
			[]string{"p.TestDiv:11", "p.TestAdd:3", "p.TestSub:7", "q.TestNew"},
			[]string{"map refresh [gate open picked kept kept 3 proven []]", "coverage map [cached stale units 3 total 4 timed_out false by_func 1 by_test 1 whole_pkgs 1]"}},
		{"units asked beside it", moved, []covermap.Taken{kept}, nil, []lang.Unit{div}, false, []lang.Unit{ran("TestDiv", 11)},
			[]string{"/root map[f:set] [p.TestDiv]"},
			[]string{"p.TestAdd:3", "p.TestSub:7", "q.TestOld", "p.TestDiv:11"},
			[]string{"coverage map [cached stale units 1 total 4 timed_out false]"}},
		{"every unit asked", moved, []covermap.Taken{kept}, nil, []lang.Unit{div}, true, every.Units,
			[]string{"/root map[f:set] every"},
			[]string{"p.TestAdd:3", "p.TestNew:7"},
			[]string{"coverage map [cached full units 2 total 2 timed_out false]"}},
		{"a proven map with fewer stale units", now, []covermap.Taken{kept}, []covermap.Taken{proven}, nil, false, []lang.Unit{ran("TestAdd", 3)},
			[]string{"/root map[f:set] [p.TestAdd:3]"},
			[]string{"p.TestProven:7", "p.TestAdd:3"},
			[]string{"map refresh [gate open picked proven kept 3 proven [1]]", "coverage map [cached stale units 1 total 2 timed_out false by_test 1]"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			run := &cannedRun{a: testrun.MapA{Map: lang.CoverageMap{Units: c.run, Packages: packages}, Ran: c.run}}
			store := &mapList{kept: c.kept, proven: c.proven}
			m, lines := asking(c.now, run, store)

			a := m.Map(testrun.MapQ{Root: "/root", Files: map[string]string{"f": "set"}, Also: c.also, All: c.all})

			if got := names(a.Map.Units); a.Problem != "" || a.TimedOut || !slices.Equal(got, c.want) || !maps.Equal(a.Map.Packages, packages) {
				t.Errorf("map %v of %v, problem %q; want %v", got, a.Map.Packages, a.Problem, c.want)
			}
			if !slices.Equal(run.asked, c.asked) {
				t.Errorf("ran %q, want %q", run.asked, c.asked)
			}
			if c.asked == nil && a.Ran != nil || c.asked != nil && !reflect.DeepEqual(a.Ran, c.run) {
				t.Errorf("results of %v, want those of the run", names(a.Ran))
			}
			if latest := (covermap.Taken{Tree: c.now, Map: a.Map}); len(store.kept) != len(c.kept)+1 || !reflect.DeepEqual(store.kept[0], latest) {
				t.Errorf("kept %v, want one more, the answer for the tree asked", store.kept)
			}
			if !slices.Equal(*lines, c.lines) {
				t.Errorf("logged %q, want %q", *lines, c.lines)
			}
		})
	}
}

// A run with a problem, killed at the timeout or not, is no map: the answer
// is the problem alone, the line has it, and the latest map stays.
func TestMapsKeepsNoMapOfAFailedRun(t *testing.T) {
	for _, timedOut := range []bool{false, true} {
		kept := covermap.Taken{Tree: was, Map: wasMap}
		run := &cannedRun{a: testrun.MapA{Map: wasMap, Ran: wasMap.Units, TimedOut: timedOut, Problem: "no map"}}
		store := &mapList{kept: []covermap.Taken{kept}}
		m, lines := asking(calc(1, "sub", "add2", "old"), run, store)

		a := m.Map(testrun.MapQ{Root: "/root", Files: map[string]string{"f": "set"}})

		if !reflect.DeepEqual(a, testrun.MapA{TimedOut: timedOut, Problem: "no map"}) {
			t.Errorf("answer %+v, want the problem alone, timed out %v", a, timedOut)
		}
		if !reflect.DeepEqual(store.kept, []covermap.Taken{kept}) {
			t.Errorf("kept %v, want the map before alone", store.kept)
		}
		want := []string{"map refresh [gate open picked kept kept 1 proven []]", fmt.Sprintf("coverage map [cached stale units 0 total 0 timed_out %v problem no map by_test 1]", timedOut)}
		if !slices.Equal(*lines, want) {
			t.Errorf("logged %q, want %q", *lines, want)
		}
	}
}

// The latest map is of the tree asked last: a tree asked again runs nothing,
// and its kept map is the latest again (#194).
func TestMapsLatestIsOfTheTreeAskedLast(t *testing.T) {
	run := &cannedRun{a: testrun.MapA{Map: wasMap, Ran: wasMap.Units}}
	store := &mapList{}
	for i, tree := range []covermap.Tree{was, calc(1, "sub", "add2", "old"), was} {
		m, _ := asking(tree, run, store)
		if a := m.Map(testrun.MapQ{Root: "/root", Files: map[string]string{"f": "set"}}); a.Problem != "" {
			t.Fatal(a.Problem)
		}
		if len(store.kept) != i+1 {
			t.Fatalf("ask %d: %d maps kept, want one more", i, len(store.kept))
		}
		if latest := store.kept[0].Tree; !reflect.DeepEqual(latest, tree) {
			t.Errorf("ask %d: the latest map is of %v, want %v", i, latest.Files, tree.Files)
		}
	}
	if len(run.asked) != 2 {
		t.Errorf("ran %q, want two runs", run.asked)
	}
}

// A tree that cannot be scanned is the problem: nothing runs, no map is
// kept and no line is logged.
func TestMapsOfATreeWithoutAScan(t *testing.T) {
	run, store := &cannedRun{}, &mapList{}
	m, lines := asking(was, run, store)

	a := m.Map(testrun.MapQ{Root: "/other", All: true})

	if !reflect.DeepEqual(a, testrun.MapA{Problem: "scanned another tree"}) || run.asked != nil || store.kept != nil || len(*lines) != 0 {
		t.Errorf("answer %+v, ran %q, kept %v, logged %q; want the scan's problem alone", a, run.asked, store.kept, *lines)
	}
}
