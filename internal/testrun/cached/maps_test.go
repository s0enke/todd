package cached

import (
	"reflect"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// mapsOverFake is a caching adapter over an in-memory one, with an empty map
// store in memory: its tree scans as now, and lines are the lines it
// logged. Nothing here reads or writes a file.
type mapsOverFake struct {
	Maps
	inner *testruntest.Maps
	store *testruntest.KeptMaps
	root  string
	lines [][]any
}

// of asks k for the map of its tree.
func (k *mapsOverFake) of(also ...lang.Unit) testrun.MapA {
	return k.Map(testrun.MapQ{Tree: testrun.Tree{Root: k.root}, Also: also})
}

func keeping(t *testing.T, now covermap.Tree, a testrun.MapA) *mapsOverFake {
	k := &mapsOverFake{inner: &testruntest.Maps{A: a}, store: &testruntest.KeptMaps{}, root: "/root"}
	k.Maps = Maps{
		Inner: k.inner,
		Kept:  k.store,
		Scan:  func(testrun.Tree) (Scanned, string) { return Scanned{Now: now}, "" },
		Log:   func(msg string, args ...any) { k.lines = append(k.lines, append([]any{msg}, args...)) },
	}
	return k
}

var calc = covermap.Tree{Files: map[string]string{"calc.go": "a"}}

var add = lang.Unit{Package: "p", Test: "TestAdd"}

var both = lang.CoverageMap{Units: []lang.Unit{add, {Package: "p", Test: "TestSub", Failed: true}}}

// withTest is a tree with one test file, its TestAdd of source src.
func withTest(hash, src string) covermap.Tree {
	return covermap.Tree{
		Files: map[string]string{"calc.go": "a", "calc_test.go": hash},
		Tests: map[string]covermap.TestFile{"calc_test.go": {Tests: map[string]string{"TestAdd": src, "TestSub": "s"}}},
	}
}

// No kept map: the inner adapter is asked for every unit, its map is the
// answer and the latest map, and one line says "full".
func TestMapsWithoutKeptMapAsksEveryUnit(t *testing.T) {
	k := keeping(t, calc, testrun.MapA{Map: both, Ran: both.Units})
	a := k.of()
	if a.Problem != "" || !reflect.DeepEqual(a.Map, both) || len(a.Ran) != 2 {
		t.Fatalf("answer = %+v", a)
	}
	if want := []testrun.MapQ{{Tree: testrun.Tree{Root: k.root}}}; !reflect.DeepEqual(k.inner.Asked, want) {
		t.Errorf("asked = %+v, want %+v", k.inner.Asked, want)
	}
	if latest, ok := k.store.Latest(k.root); !ok || !reflect.DeepEqual(latest.Map, both) || !reflect.DeepEqual(latest.Tree.Files, calc.Files) {
		t.Errorf("latest map = %v, %v", latest, ok)
	}
	if len(k.lines) != 1 || !slices.Contains(k.lines[0], any("full")) {
		t.Errorf("lines = %v", k.lines)
	}
}

// No stale unit: the kept map is the answer, the inner adapter is not
// asked, no line.
func TestMapsWithoutStaleUnitAsksNothing(t *testing.T) {
	k := keeping(t, calc, testrun.MapA{})
	if err := k.store.Save(k.root, covermap.Cache{Tree: calc, Map: both}); err != nil {
		t.Fatal(err)
	}
	a := k.of()
	if a.Problem != "" || !reflect.DeepEqual(a.Map, both) || a.Ran != nil {
		t.Fatalf("answer = %+v", a)
	}
	if len(k.inner.Asked) != 0 || len(k.lines) != 0 {
		t.Errorf("asked = %v, lines = %v, want none", k.inner.Asked, k.lines)
	}
}

// Units asked beside the map with no stale unit: the inner adapter is
// asked for those only, and the kept map keeps the others.
func TestMapsAsksOnlyTheUnitsAskedBesideIt(t *testing.T) {
	k := keeping(t, calc, testrun.MapA{Map: lang.CoverageMap{Units: []lang.Unit{add}}, Ran: []lang.Unit{add}})
	if err := k.store.Save(k.root, covermap.Cache{Tree: calc, Map: both}); err != nil {
		t.Fatal(err)
	}
	a := k.of(add)
	if a.Problem != "" || len(a.Ran) != 1 || len(a.Map.Units) != 2 {
		t.Fatalf("answer = %+v", a)
	}
	if want := []testrun.MapQ{{Tree: testrun.Tree{Root: k.root}, Only: []lang.Unit{add}}}; !reflect.DeepEqual(k.inner.Asked, want) {
		t.Errorf("asked = %+v, want %+v", k.inner.Asked, want)
	}
}

// A stale unit: the inner adapter is asked for it only, the kept map keeps
// the other, the merged map is the latest, and the line says "stale" with
// the cause.
func TestMapsAsksOnlyTheStaleUnits(t *testing.T) {
	was := both
	was.Packages = map[string]string{"p": "."}
	now := withTest("t2", "2")
	k := keeping(t, now, testrun.MapA{Map: lang.CoverageMap{Units: []lang.Unit{add}, Packages: was.Packages}, Ran: []lang.Unit{add}})
	if err := k.store.Save(k.root, covermap.Cache{Tree: withTest("t1", "1"), Map: was}); err != nil {
		t.Fatal(err)
	}
	a := k.of()
	if a.Problem != "" || len(a.Ran) != 1 || len(a.Map.Units) != 2 {
		t.Fatalf("answer = %+v", a)
	}
	if want := []testrun.MapQ{{Tree: testrun.Tree{Root: k.root}, Only: []lang.Unit{add}}}; !reflect.DeepEqual(k.inner.Asked, want) {
		t.Errorf("asked = %+v, want %+v", k.inner.Asked, want)
	}
	if latest, ok := k.store.Latest(k.root); !ok || !reflect.DeepEqual(latest.Tree.Files, now.Files) || len(latest.Map.Units) != 2 {
		t.Errorf("latest map = %v, %v", latest, ok)
	}
	if len(k.lines) != 1 || !slices.Contains(k.lines[0], any("stale")) || !slices.Contains(k.lines[0], any("by_test")) {
		t.Errorf("lines = %v", k.lines)
	}
}

// The inner adapter's problem is the answer: no map is saved, and the
// line holds the problem.
func TestMapsInnerProblemSavesNoMap(t *testing.T) {
	for _, timedOut := range []bool{false, true} {
		k := keeping(t, calc, testrun.MapA{TimedOut: timedOut, Problem: "no map"})
		a := k.of()
		if a.Problem != "no map" || a.TimedOut != timedOut || len(a.Map.Units) != 0 || a.Ran != nil {
			t.Fatalf("answer = %+v", a)
		}
		if _, ok := k.store.Latest(k.root); ok {
			t.Error("a map was saved")
		}
		if len(k.lines) != 1 || !slices.Contains(k.lines[0], any("no map")) {
			t.Errorf("lines = %v", k.lines)
		}
	}
}

// The latest map is the map of the tree asked last: a tree asked again
// asks the inner adapter nothing, and its kept map is the latest again.
func TestMapsOfTheTreeAskedLastIsLatest(t *testing.T) {
	other := covermap.Tree{Files: map[string]string{"calc.go": "b"}}
	k := keeping(t, calc, testrun.MapA{Map: both, Ran: both.Units})
	scans := func(now covermap.Tree) {
		k.Scan = func(testrun.Tree) (Scanned, string) { return Scanned{Now: now}, "" }
	}
	for _, now := range []covermap.Tree{calc, other} {
		scans(now)
		if a := k.Map(testrun.MapQ{Tree: testrun.Tree{Root: k.root}, All: true}); a.Problem != "" {
			t.Fatal(a.Problem)
		}
	}
	if latest, _ := k.store.Latest(k.root); !reflect.DeepEqual(latest.Tree.Files, other.Files) {
		t.Fatalf("latest map is of %v, want %v", latest.Tree.Files, other.Files)
	}
	scans(calc)
	if a := k.of(); a.Problem != "" || len(k.inner.Asked) != 2 {
		t.Fatalf("problem = %q, asked = %v", a.Problem, k.inner.Asked)
	}
	if latest, _ := k.store.Latest(k.root); !reflect.DeepEqual(latest.Tree.Files, calc.Files) {
		t.Errorf("latest map is of %v, want %v", latest.Tree.Files, calc.Files)
	}
}

// A tree that cannot be scanned is a problem, and nothing is asked.
func TestMapsScanProblemAsksNothing(t *testing.T) {
	k := keeping(t, calc, testrun.MapA{Map: both})
	k.Scan = func(testrun.Tree) (Scanned, string) { return Scanned{}, "no copy" }
	if a := k.of(); a.Problem != "no copy" || len(k.inner.Asked) != 0 {
		t.Errorf("answer = %+v, asked = %v", a, k.inner.Asked)
	}
}

// Some units' coverage is no map of the tree: the question goes to the
// inner adapter as it is, and nothing is kept.
func TestMapsOfSomeUnitsGoesThrough(t *testing.T) {
	k := keeping(t, calc, testrun.MapA{Map: lang.CoverageMap{Units: []lang.Unit{add}}})
	q := testrun.MapQ{Tree: testrun.Tree{Root: k.root}, Only: []lang.Unit{add}}
	if a := k.Map(q); len(a.Map.Units) != 1 || !reflect.DeepEqual(k.inner.Asked, []testrun.MapQ{q}) {
		t.Errorf("answer = %+v, asked = %+v", a, k.inner.Asked)
	}
	if _, ok := k.store.Latest(k.root); ok {
		t.Error("a map was saved")
	}
}
