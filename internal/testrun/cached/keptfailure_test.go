package cached

import (
	"reflect"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun"
)

// A failed data set is asked for as its whole test: if that now fails before
// it comes to the data set, its own failure is the result. If only the data
// set is gone, the others have their new results (#2095).
func TestMapsAsksForTheTestOfAKeptFailedDataSet(t *testing.T) {
	failed := func(test string) lang.Unit {
		u := ran(test, 9)
		u.Failed = true
		return u
	}
	before := lang.CoverageMap{Units: []lang.Unit{ran("TestAdd", 1), ran("TestDiv/ok", 9), failed("TestDiv/by/zero")}, Packages: packages}
	for _, c := range []struct {
		name  string
		gives lang.Unit
		units []string
		green bool
	}{
		{"it fails before its data sets", failed("TestDiv"), []string{"p.TestAdd:1", "p.TestDiv:9"}, false},
		{"only the data set is gone", ran("TestDiv/ok", 5), []string{"p.TestAdd:1", "p.TestDiv/ok:5"}, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			run := &rerun{units: []lang.Unit{c.gives}}
			m, _ := asking(was, run, &mapList{kept: []covermap.Taken{{Tree: was, Map: before}}})

			a := m.Map(testrun.MapQ{Root: "/root", Files: map[string]string{"f": "set"}, Unseen: true})

			if want := [][]string{{"p.TestDiv:9"}}; !reflect.DeepEqual(run.asked, want) {
				t.Errorf("asked for %q, want %q", run.asked, want)
			}
			if got := names(a.Map.Units); a.Problem != "" || !slices.Equal(got, c.units) || covermap.Green(a.Map) != c.green {
				t.Errorf("map %+v, problem %q; want units %q, green: %v", a.Map.Units, a.Problem, c.units, c.green)
			}
		})
	}
}

// A kept failure of a test that the tree no longer has is not asked for: with
// nothing stale the run is of no unit, so a timeout of it is of no test
// (#2095).
func TestMapsAsksForNoKeptFailureOfADeletedTest(t *testing.T) {
	div := ran("TestDiv", 9)
	div.Failed = true
	with := calc(1, "sub", "add", "old")
	with.Files["p/calc_test.go"] = "add and div"
	with.Tests["p/calc_test.go"] = covermap.TestFile{Tests: map[string]string{"TestAdd": "add", "TestDiv": "div"}}
	before := lang.CoverageMap{Units: []lang.Unit{ran("TestAdd", 1), div}, Packages: packages}
	run := &cannedRun{a: testrun.MapA{Map: lang.CoverageMap{Packages: packages}}}
	m, lines := asking(was, run, &mapList{kept: []covermap.Taken{{Tree: with, Map: before}}})

	a := m.Map(testrun.MapQ{Root: "/root", Files: map[string]string{"f": "set"}, Unseen: true})

	if want := []string{"/root map[f:set] []"}; !slices.Equal(run.asked, want) {
		t.Errorf("ran %q, want %q", run.asked, want)
	}
	if got, want := names(a.Map.Units), []string{"p.TestAdd:1"}; a.Problem != "" || !slices.Equal(got, want) {
		t.Errorf("map of %q, problem %q; want %q", got, a.Problem, want)
	}
	if want := []string{"coverage map [cached stale units 0 total 1 timed_out false]"}; !slices.Equal(*lines, want) {
		t.Errorf("logged %q, want %q", *lines, want)
	}
}

// The coverage map line of a run of every unit names no kept failure: they
// are not why it ran (#2095).
func TestMapsLogsNoKeptFailureOfAFullRun(t *testing.T) {
	div := ran("TestDiv", 9)
	div.Failed = true
	now := calc(1, "sub", "add", "old")
	now.Environment = "another"
	run := &rerun{units: []lang.Unit{ran("TestDiv", 9)}}
	m, lines := asking(now, run, &mapList{kept: []covermap.Taken{{Tree: was, Map: lang.CoverageMap{Units: []lang.Unit{div}, Packages: packages}}}})

	m.Map(testrun.MapQ{Root: "/root", Files: map[string]string{"f": "set"}, Unseen: true})

	if got, want := (*lines)[len(*lines)-1], "coverage map [cached full units 1 total 1 timed_out false]"; got != want {
		t.Errorf("logged %q, want %q", got, want)
	}
}

// The coverage map line counts the kept failures beside the stale units
// (#2095, #1015).
func TestMapsLogsTheKeptFailures(t *testing.T) {
	failed := func(test string) lang.Unit {
		u := ran(test, 9)
		u.Failed = true
		return u
	}
	before := lang.CoverageMap{Units: []lang.Unit{ran("TestSub", 5), failed("TestDiv"), failed("TestMod")}, Packages: packages}
	run := &rerun{units: []lang.Unit{ran("TestSub", 5), ran("TestDiv", 9), ran("TestMod", 9)}}
	m, lines := asking(calc(1, "sub2", "add", "old"), run, &mapList{kept: []covermap.Taken{{Tree: was, Map: before}}})

	m.Map(testrun.MapQ{Root: "/root", Files: map[string]string{"f": "set"}, Unseen: true})

	want := []string{"map refresh [gate open picked kept kept 1 proven []]", "coverage map [cached stale units 3 total 3 timed_out false by_func 1 by_failed 2]"}
	if !slices.Equal(*lines, want) {
		t.Errorf("logged %q, want %q", *lines, want)
	}
}

// The coverage map line names a single kept failure too, also as the only cause
// of the run (#2095).
func TestMapsLogsOneKeptFailure(t *testing.T) {
	div := ran("TestDiv", 9)
	div.Failed = true
	before := lang.CoverageMap{Units: []lang.Unit{ran("TestAdd", 1), div}, Packages: packages}
	run := &rerun{units: []lang.Unit{ran("TestDiv", 9)}}
	m, lines := asking(was, run, &mapList{kept: []covermap.Taken{{Tree: was, Map: before}}})

	m.Map(testrun.MapQ{Root: "/root", Files: map[string]string{"f": "set"}, Unseen: true})

	if want := []string{"coverage map [cached stale units 1 total 2 timed_out false by_failed 1]"}; !slices.Equal(*lines, want) {
		t.Errorf("logged %q, want %q", *lines, want)
	}
}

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
		now    covermap.Tree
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
			m, _ := asking(c.now, run, &mapList{kept: []covermap.Taken{{Tree: was, Map: before}}})

			a := m.Map(testrun.MapQ{Root: "/root", Files: map[string]string{"f": "set"}, Unseen: c.unseen})

			if !reflect.DeepEqual(run.asked, c.asked) {
				t.Errorf("asked for %q, want %q", run.asked, c.asked)
			}
			if got := names(a.Map.Units); a.Problem != "" || !slices.Equal(got, c.units) || covermap.Green(a.Map) == c.failed {
				t.Errorf("map %+v, problem %q; want units %q, a failure: %v", a.Map.Units, a.Problem, c.units, c.failed)
			}
		})
	}
}
