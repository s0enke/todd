package cached

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun"
)

// A proven map that notes a data set as missing hides no older one without
// notes: the refresh starts from that one (#2060).
func TestRefreshBaseReadsOnAfterAProvenMapWithAMissingDataSet(t *testing.T) {
	noted := covermap.Taken{Map: lang.CoverageMap{Units: []lang.Unit{ran("TestNoted", 1)}}, Missing: []lang.UnitID{{"p", "TestTab/b"}}}
	older := covermap.Taken{Map: lang.CoverageMap{Units: []lang.Unit{ran("TestOlder", 1), ran("TestSub", 5)}}}
	store := &mapList{kept: []covermap.Taken{{Map: wasMap}}, proven: []covermap.Taken{noted, older}}
	left := map[string]int{"TestNoted": 0, "TestOlder": 1, "TestAdd": 2} // by the map's first test
	staleOf := func(c covermap.Taken) leftStale {
		return leftStale{units: c.Map.Units[:left[c.Map.Units[0].Test]]}
	}

	from, _ := refreshStart(store, lined(func(string, ...any) {}), "/root", covermap.Tree{}, staleOf)

	if got := names(from.Map.Units); !slices.Equal(got, []string{"p.TestOlder:1", "p.TestSub:5"}) {
		t.Errorf("started from the map of %v, want the older proven map", got)
	}
}

// A map refresh takes no proven map that notes a data set as missing, though
// it leaves fewer stale units: the map it saves has no notes, so the data set
// would leave it without a trace (#2060). From the kept map it stays.
func TestRefreshTakesNoProvenMapWithAMissingDataSet(t *testing.T) {
	now := calc(1, "sub2", "add", "new")
	a, b := ran("TestTab/a", 9), ran("TestTab/b", 9)
	kept := covermap.Taken{Tree: was, Map: lang.CoverageMap{Units: []lang.Unit{ran("TestAdd", 1), ran("TestSub", 5), a, b, oldQ}, Packages: packages}}
	proven := covermap.Taken{Tree: now, Map: lang.CoverageMap{Units: []lang.Unit{ran("TestAdd", 1), ran("TestSub", 5), a, oldQ}, Packages: packages}, Missing: []lang.UnitID{{"p", "TestTab/b"}}}
	store := &mapList{kept: []covermap.Taken{kept}, proven: []covermap.Taken{proven}}
	rerun := []lang.Unit{ran("TestSub", 5), oldQ}
	run := &cannedRun{a: testrun.MapA{Map: lang.CoverageMap{Units: rerun, Packages: packages}, Ran: rerun}}
	m, lines := asking(now, run, store)

	m.Map(testrun.MapQ{Root: "/root", Files: map[string]string{"f": "set"}})

	if len(run.asked) != 1 || run.asked[0] != "/root map[f:set] [p.TestSub:5 q.]" {
		t.Errorf("ran %q, want what the kept map leaves, once", run.asked)
	}
	if got := names(store.kept[0].Map.Units); !slices.Contains(got, "p.TestTab/b:9") {
		t.Errorf("saved a map of %v, want p.TestTab/b in it", got)
	}
	if want := "map refresh [gate open picked kept kept 2 proven []]"; len(*lines) != 2 || (*lines)[0] != want {
		t.Errorf("logged %q, want %q first", *lines, want)
	}
}
