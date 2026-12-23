export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
cat > internal/runport/cached/maps.go <<'GO'
package cached

import (
	"time"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runport"
)

// Scanned is a tree as the map rules read it: its scan, a copy of it to
// read lines from, and the language's answers about its lines.
type Scanned struct {
	Now         covcache.Tree
	Dir         string
	Standing    func([]lang.Line) (map[lang.Line]lang.Stand, error)
	Conversions func([]lang.Line) ([]lang.Line, error)
}

// Maps is Inner with the maps it answered kept (#145): for the map of a
// tree it asks Inner only for the units the nearest kept map is stale
// for, merges the answer in and saves the result as the latest map.
type Maps struct {
	Inner runport.Maps
	Scan  func(runport.Tree) (Scanned, string)
	Log   func(msg string, args ...any)
}

func (c Maps) Map(q runport.MapQ) runport.MapA {
	if q.Only != nil {
		return c.Inner.Map(q) // some units' coverage: no map of the tree, none kept
	}
	start := time.Now()
	s, problem := c.Scan(q.Tree)
	if problem != "" {
		return runport.MapA{Problem: problem}
	}
	now, all := s.Now, q.All
	kept, _ := covcache.Nearest(q.Root, now)    // none yet: StaleThrough says every unit
	only := append([]lang.Unit(nil), q.Also...) // never the caller's array
	// The stale entries by cause, for the coverage map line (#1015).
	var causes []any
	if !all {
		stale, by, every := covcache.StaleWith(kept, now, s.Dir, s.Standing, s.Conversions) // an unseen file through standing lines (#920)
		all = every
		only = append(only, stale...)
		for _, k := range []string{"by_func", "by_dir", "by_test", "by_unseen", "by_decl", "by_conv", "whole_pkgs"} {
			if by[k] > 0 {
				causes = append(causes, k, by[k])
			}
		}
	}
	if !all && len(only) == 0 {
		m := covcache.Moved(kept.Map, kept.Tree, now)
		_ = covcache.Save(q.Root, covcache.Cache{Tree: now, Map: m}) // the map of now: of HEAD if clean (#194)
		return runport.MapA{Map: m}
	}
	// Each map run logs one "coverage map" line (#532): in full or only the
	// stale units, how many ran and how many the map holds, from todd's own
	// values, and the stale entries by cause; a hit above runs nothing and
	// logs none.
	kind := "stale"
	if all {
		only, kind = nil, "full"
	}
	a := c.Inner.Map(runport.MapQ{Tree: q.Tree, Only: only})
	if a.Problem != "" {
		c.Log("coverage map", append([]any{"ms", time.Since(start).Milliseconds(), "cached", kind, "units", 0, "total", 0, "timed_out", a.TimedOut, "problem", a.Problem}, causes...)...)
		return runport.MapA{TimedOut: a.TimedOut, Problem: a.Problem}
	}
	cov := a.Map
	if only != nil {
		var whole []string // packages re-run whole
		for _, u := range only {
			if u.Test == "" {
				whole = append(whole, u.Package)
			}
		}
		cov = covcache.Merge(covcache.Moved(covcache.Forget(kept.Map, only), kept.Tree, now), cov, whole...) // a data set gone leaves the map (#227)
	}
	_ = covcache.Save(q.Root, covcache.Cache{Tree: now, Map: cov}) // no cache: the next map is built in full
	c.Log("coverage map", append([]any{"ms", time.Since(start).Milliseconds(), "cached", kind, "units", len(a.Ran), "total", len(cov.Units), "timed_out", false}, causes...)...)
	return runport.MapA{Map: cov, Ran: a.Ran}
}
GO
cat > internal/runport/cached/maps_test.go <<'GO'
package cached

import (
	"reflect"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runport"
	"github.com/s0enke/todd/internal/runport/fake"
)

// kept is a caching adapter over an in-memory one, with an empty map
// store: its tree scans as now, and lines are the lines it logged.
type kept struct {
	Maps
	inner *fake.Maps
	root  string
	lines [][]any
}

func keeping(t *testing.T, now covcache.Tree, a runport.MapA) *kept {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	k := &kept{inner: &fake.Maps{A: a}, root: t.TempDir()}
	k.Maps = Maps{
		Inner: k.inner,
		Scan:  func(runport.Tree) (Scanned, string) { return Scanned{Now: now}, "" },
		Log:   func(msg string, args ...any) { k.lines = append(k.lines, append([]any{msg}, args...)) },
	}
	return k
}

// of asks k for the map of its tree.
func (k *kept) of(also ...lang.Unit) runport.MapA {
	return k.Map(runport.MapQ{Tree: runport.Tree{Root: k.root}, Also: also})
}

var (
	calc = covcache.Tree{Files: map[string]string{"calc.go": "a"}}
	add  = lang.Unit{Package: "p", Test: "TestAdd"}
	both = lang.CoverageMap{Units: []lang.Unit{add, {Package: "p", Test: "TestSub", Failed: true}}}
)

// No kept map: the inner adapter is asked for every unit, its map is the
// answer and the latest map, and one line says "full".
func TestMapsWithoutKeptMapAsksEveryUnit(t *testing.T) {
	k := keeping(t, calc, runport.MapA{Map: both, Ran: both.Units})
	a := k.of()
	if a.Problem != "" || !reflect.DeepEqual(a.Map, both) || len(a.Ran) != 2 {
		t.Fatalf("answer = %+v", a)
	}
	if want := []runport.MapQ{{Tree: runport.Tree{Root: k.root}}}; !reflect.DeepEqual(k.inner.Asked, want) {
		t.Errorf("asked = %+v, want %+v", k.inner.Asked, want)
	}
	if latest, ok := covcache.Load(k.root); !ok || !reflect.DeepEqual(latest.Map, both) || !reflect.DeepEqual(latest.Tree.Files, calc.Files) {
		t.Errorf("latest map = %v, %v", latest, ok)
	}
	if len(k.lines) != 1 || !slices.Contains(k.lines[0], any("full")) {
		t.Errorf("lines = %v", k.lines)
	}
}

// No stale unit: the kept map is the answer, the inner adapter is not
// asked, no line.
func TestMapsWithoutStaleUnitAsksNothing(t *testing.T) {
	k := keeping(t, calc, runport.MapA{})
	if err := covcache.Save(k.root, covcache.Cache{Tree: calc, Map: both}); err != nil {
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
	k := keeping(t, calc, runport.MapA{Map: lang.CoverageMap{Units: []lang.Unit{add}}, Ran: []lang.Unit{add}})
	if err := covcache.Save(k.root, covcache.Cache{Tree: calc, Map: both}); err != nil {
		t.Fatal(err)
	}
	a := k.of(add)
	if a.Problem != "" || len(a.Ran) != 1 || len(a.Map.Units) != 2 {
		t.Fatalf("answer = %+v", a)
	}
	if want := []runport.MapQ{{Tree: runport.Tree{Root: k.root}, Only: []lang.Unit{add}}}; !reflect.DeepEqual(k.inner.Asked, want) {
		t.Errorf("asked = %+v, want %+v", k.inner.Asked, want)
	}
}

// withTest is a tree with one test file, its TestAdd of source src.
func withTest(hash, src string) covcache.Tree {
	return covcache.Tree{
		Files: map[string]string{"calc.go": "a", "calc_test.go": hash},
		Tests: map[string]covcache.TestFile{"calc_test.go": {Tests: map[string]string{"TestAdd": src, "TestSub": "s"}}},
	}
}

// A stale unit: the inner adapter is asked for it only, the kept map keeps
// the other, the merged map is the latest, and the line says "stale" with
// the cause.
func TestMapsAsksOnlyTheStaleUnits(t *testing.T) {
	was := both
	was.Packages = map[string]string{"p": "."}
	now := withTest("t2", "2")
	k := keeping(t, now, runport.MapA{Map: lang.CoverageMap{Units: []lang.Unit{add}, Packages: was.Packages}, Ran: []lang.Unit{add}})
	if err := covcache.Save(k.root, covcache.Cache{Tree: withTest("t1", "1"), Map: was}); err != nil {
		t.Fatal(err)
	}
	a := k.of()
	if a.Problem != "" || len(a.Ran) != 1 || len(a.Map.Units) != 2 {
		t.Fatalf("answer = %+v", a)
	}
	if want := []runport.MapQ{{Tree: runport.Tree{Root: k.root}, Only: []lang.Unit{add}}}; !reflect.DeepEqual(k.inner.Asked, want) {
		t.Errorf("asked = %+v, want %+v", k.inner.Asked, want)
	}
	if latest, ok := covcache.Load(k.root); !ok || !reflect.DeepEqual(latest.Tree.Files, now.Files) || len(latest.Map.Units) != 2 {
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
		k := keeping(t, calc, runport.MapA{TimedOut: timedOut, Problem: "no map"})
		a := k.of()
		if a.Problem != "no map" || a.TimedOut != timedOut || len(a.Map.Units) != 0 || a.Ran != nil {
			t.Fatalf("answer = %+v", a)
		}
		if _, ok := covcache.Load(k.root); ok {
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
	other := covcache.Tree{Files: map[string]string{"calc.go": "b"}}
	k := keeping(t, calc, runport.MapA{Map: both, Ran: both.Units})
	scans := func(now covcache.Tree) {
		k.Scan = func(runport.Tree) (Scanned, string) { return Scanned{Now: now}, "" }
	}
	for _, now := range []covcache.Tree{calc, other} {
		scans(now)
		if a := k.Map(runport.MapQ{Tree: runport.Tree{Root: k.root}, All: true}); a.Problem != "" {
			t.Fatal(a.Problem)
		}
	}
	if latest, _ := covcache.Load(k.root); !reflect.DeepEqual(latest.Tree.Files, other.Files) {
		t.Fatalf("latest map is of %v, want %v", latest.Tree.Files, other.Files)
	}
	scans(calc)
	if a := k.of(); a.Problem != "" || len(k.inner.Asked) != 2 {
		t.Fatalf("problem = %q, asked = %v", a.Problem, k.inner.Asked)
	}
	if latest, _ := covcache.Load(k.root); !reflect.DeepEqual(latest.Tree.Files, calc.Files) {
		t.Errorf("latest map is of %v, want %v", latest.Tree.Files, calc.Files)
	}
}

// A tree that cannot be scanned is a problem, and nothing is asked.
func TestMapsScanProblemAsksNothing(t *testing.T) {
	k := keeping(t, calc, runport.MapA{Map: both})
	k.Scan = func(runport.Tree) (Scanned, string) { return Scanned{}, "no copy" }
	if a := k.of(); a.Problem != "no copy" || len(k.inner.Asked) != 0 {
		t.Errorf("answer = %+v, asked = %v", a, k.inner.Asked)
	}
}

// Some units' coverage is no map of the tree: the question goes to the
// inner adapter as it is, and nothing is kept.
func TestMapsOfSomeUnitsGoesThrough(t *testing.T) {
	k := keeping(t, calc, runport.MapA{Map: lang.CoverageMap{Units: []lang.Unit{add}}})
	q := runport.MapQ{Tree: runport.Tree{Root: k.root}, Only: []lang.Unit{add}}
	if a := k.Map(q); len(a.Map.Units) != 1 || !reflect.DeepEqual(k.inner.Asked, []runport.MapQ{q}) {
		t.Errorf("answer = %+v, asked = %+v", a, k.inner.Asked)
	}
	if _, ok := covcache.Load(k.root); ok {
		t.Error("a map was saved")
	}
}
GO
