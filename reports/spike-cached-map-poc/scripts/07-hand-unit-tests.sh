export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# Hand: rf left runner/maprules.go with only its package line; delete it.
# Hand: unit tests of the map rules with a fake coverage run (#1597's list).
[ "$(grep -c . internal/runner/maprules.go)" = 1 ] && rm internal/runner/maprules.go
cat > internal/runport/cached/maprules_test.go <<'GO'
package cached

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
)

// fakeRun is a coverage run with no shadow copy and no tool: the tree it
// scans, its answer, and what the rules asked of it.
type fakeRun struct {
	now      covcache.Tree
	cov      lang.CoverageMap
	timedOut bool
	err      error

	asked  [][]lang.Unit // each Units call's only
	passed map[lang.UnitID]bool
	lines  [][]any
}

func (f *fakeRun) Shadow() (string, covcache.Tree, func(), string) {
	return "", f.now, func() {}, ""
}
func (f *fakeRun) Standing() func([]lang.Line) (map[lang.Line]lang.Stand, error) { return nil }
func (f *fakeRun) Conversions() func([]lang.Line) ([]lang.Line, error)           { return nil }
func (f *fakeRun) Units(_ string, only []lang.Unit) (lang.CoverageMap, bool, error) {
	f.asked = append(f.asked, only)
	return f.cov, f.timedOut, f.err
}
func (f *fakeRun) Passed(passed map[lang.UnitID]bool) { f.passed = passed }
func (f *fakeRun) LogLine(msg string, args ...any) {
	f.lines = append(f.lines, append([]any{msg}, args...))
}

// project is a project root with an empty map store.
func project(t *testing.T) string {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	return t.TempDir()
}

var (
	tree = covcache.Tree{Files: map[string]string{"calc.go": "a"}}
	two  = lang.CoverageMap{Units: []lang.Unit{{Package: "p", Test: "TestAdd"}, {Package: "p", Test: "TestSub", Failed: true}}}
)

// No kept map: every unit runs, the map is saved as the latest, the passes
// are stored and the failure is not (Q98), and one line says "full".
func TestMapWithoutKeptMapRunsInFull(t *testing.T) {
	root, run := project(t), &fakeRun{now: tree, cov: two}
	m, ran, timedOut, problem := Map(run, root, nil, false)
	if problem != "" || timedOut || !reflect.DeepEqual(m, two) || len(ran) != 2 {
		t.Fatalf("Map = %v, %v, %v, %q", m, ran, timedOut, problem)
	}
	if len(run.asked) != 1 || run.asked[0] != nil {
		t.Errorf("asked = %v, want one run of every unit", run.asked)
	}
	if want := (map[lang.UnitID]bool{{Package: "p", Test: "TestAdd"}: true}); !reflect.DeepEqual(run.passed, want) {
		t.Errorf("passed = %v, want %v", run.passed, want)
	}
	if kept, ok := covcache.Load(root); !ok || !reflect.DeepEqual(kept.Map, two) || !reflect.DeepEqual(kept.Tree.Files, tree.Files) {
		t.Errorf("latest map = %v, %v", kept, ok)
	}
	if len(run.lines) != 1 || !slices.Contains(run.lines[0], any("full")) {
		t.Errorf("lines = %v", run.lines)
	}
}

// No stale unit: the kept map is the answer, nothing runs, no line.
func TestMapWithoutStaleUnitRunsNothing(t *testing.T) {
	root, run := project(t), &fakeRun{now: tree}
	if err := covcache.Save(root, covcache.Cache{Tree: tree, Map: two}); err != nil {
		t.Fatal(err)
	}
	m, ran, _, problem := Map(run, root, nil, false)
	if problem != "" || !reflect.DeepEqual(m, two) || ran != nil {
		t.Fatalf("Map = %v, %v, %q", m, ran, problem)
	}
	if len(run.asked) != 0 || len(run.lines) != 0 {
		t.Errorf("asked = %v, lines = %v, want none", run.asked, run.lines)
	}
}

// Units asked beside the map run with no stale unit: only those run, and
// the kept map keeps the others.
func TestMapRunsUnitsAskedBesideIt(t *testing.T) {
	root, add := project(t), lang.Unit{Package: "p", Test: "TestAdd"}
	run := &fakeRun{now: tree, cov: lang.CoverageMap{Units: []lang.Unit{add}}}
	if err := covcache.Save(root, covcache.Cache{Tree: tree, Map: two}); err != nil {
		t.Fatal(err)
	}
	m, ran, _, problem := Map(run, root, []lang.Unit{add}, false)
	if problem != "" || len(ran) != 1 || len(m.Units) != 2 {
		t.Fatalf("Map = %v, %v, %q", m, ran, problem)
	}
	if want := [][]lang.Unit{{add}}; !reflect.DeepEqual(run.asked, want) {
		t.Errorf("asked = %v, want %v", run.asked, want)
	}
}

// A failed or killed run is a problem: no map is saved, no pass stored.
func TestMapFailedRunSavesNoMap(t *testing.T) {
	for _, tc := range []struct {
		name     string
		timedOut bool
		err      error
	}{{"failed", false, errors.New("exit 2")}, {"killed", true, nil}} {
		t.Run(tc.name, func(t *testing.T) {
			root, run := project(t), &fakeRun{now: tree, cov: two, timedOut: tc.timedOut, err: tc.err}
			m, ran, timedOut, problem := Map(run, root, nil, false)
			if problem == "" || timedOut != tc.timedOut || len(m.Units) != 0 || ran != nil {
				t.Fatalf("Map = %v, %v, %v, %q", m, ran, timedOut, problem)
			}
			if _, ok := covcache.Load(root); ok || run.passed != nil {
				t.Errorf("a map or a pass was stored: passed = %v", run.passed)
			}
			if len(run.lines) != 1 || !slices.Contains(run.lines[0], any(problem)) {
				t.Errorf("lines = %v", run.lines)
			}
		})
	}
}
GO
