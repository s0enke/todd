package mutation

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

const (
	callsCalc = "rate=1\nadd() {\n\techo $(used)\n}\n"
	callsLib  = "used() {\n\techo 1\n}\nunused() {\n\techo 2\n}\n"
)

// callsCheck is a mapped pass one of add in calc, whose test links lib and
// could call add and used, but not unused.
type callsCheck struct {
	root   string
	k      lang.Language
	c      runner.Config
	unit   lang.Unit
	facts  SelectionFacts
	noMap  string // the run's tree has no map: the last green's counts
	logged int    // the key lines of the checks before
}

// callsNameless is mapped as an adapter that says what a test could call, but
// not which test caught a mutant: it is no lang.CatchNamer.
type callsNameless struct {
	lang.Language
	lang.TestCaller
	k mapped
}

func (n callsNameless) Fingerprint() []string { return n.k.Fingerprint() }

func (n callsNameless) TestIDs(pkg, testOnly []lang.Shape) map[string]string {
	return n.k.TestIDs(pkg, testOnly)
}

func (n callsNameless) MutantReads(report []byte) map[string]*lang.Reads {
	return n.k.MutantReads(report)
}

func newCallsCheck(t *testing.T) *callsCheck {
	t.Helper()
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // the user's cache on macOS
	c := runner.LoadConfig()
	c.TestTimeout, c.Cache, c.Metrics = 10*time.Second, t.TempDir(), filepath.Join(t.TempDir(), "metrics.jsonl")
	reach := map[string]map[string]bool{"calc": {"calc": true, "lib": true}}
	built := map[string]bool{"calc/calc.toy": true, "lib/lib.toy": true, "other/other.toy": true}
	return &callsCheck{
		root: fixture.Committed(t, map[string]string{
			"calc/calc.toy":      callsCalc,
			"calc/calc_test.toy": ". ./calc/calc.toy\n. ./lib/lib.toy\ntest_add() {\n\tadd\n}\n",
			"lib/lib.toy":        callsLib,
			"other/other.toy":    "one() {\n\techo 1\n}\n",
		}),
		k: mapped{
			killed:  map[string][]lang.Mutant{"add": nil},
			escaped: map[string][]lang.Mutant{"add": {removed("calc/calc.toy", 3, "\techo $(used)")}},
			log:     filepath.Join(t.TempDir(), "runs"),
		},
		c:    c,
		unit: lang.Unit{Package: "example/calc", Test: "test_add", Read: &lang.Reads{}},
		facts: SelectionFacts{
			Reach: reach,
			Built: built,
			Calls: Calls{
				Of: map[string]map[string]map[lang.Function]bool{"calc": {"test_add": {
					{File: "calc/calc.toy", Name: "add"}: true,
					{File: "lib/lib.toy", Name: "used"}:  true,
				}}},
				Reach: reach,
				Built: built,
			},
		},
	}
}

// run is one check: the key lines that it logged.
func (r *callsCheck) run(t *testing.T) []string {
	t.Helper()
	r.c.Outcomes = &runner.OutcomeCache{Lang: r.k, Root: r.root}
	cov := lang.CoverageMap{Packages: map[string]string{"example/calc": "calc"}, Units: []lang.Unit{r.unit}}
	r.facts.LastGreen = cov
	maps := testruntest.MapOf(cov)
	if r.noMap != "" {
		maps = &testruntest.Maps{A: testrun.MapA{Problem: r.noMap}}
	}
	targets := map[string]cycle.Target{"calc": {Funcs: []string{"add"}}}
	s := BoundSelection(maps, r.k, r.c, r.root, nil, r.facts)
	if _, problem := PassOneMappedBy(runwire.Broker, git.Adapter{}, targets, r.k, s, r.c, r.root, map[string]string{}, func(lang.Mutant) bool { return true }); problem != "" {
		t.Fatal(problem)
	}
	all := functionLines(t, r.c.Metrics)
	lines := all[r.logged:]
	r.logged = len(all)
	return lines
}

func (r *callsCheck) write(t *testing.T, file, src string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(r.root, file), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
}

// With the functions that the tests could call known, an answer outlives each
// change that they and the mutants' diffs do not see (#2069).
func TestPassOneMappedByTheFunctionsThatTheTestsCouldCall(t *testing.T) {
	hit, miss := []string{"hit functions add"}, []string{"miss functions add"}
	for _, tc := range []struct {
		name, file, src string
		want            []string
	}{
		{"nothing", "lib/lib.toy", callsLib, hit},
		{"the body of a function that no test could call", "lib/lib.toy", "used() {\n\techo 1\n}\nunused() {\n\techo 9\n}\n", hit},
		{"a file that is not linked", "other/other.toy", "one() {\n\techo 9\n}\n", hit},
		{"the body of a function that a test could call", "lib/lib.toy", "used() {\n\techo 9\n}\nunused() {\n\techo 2\n}\n", miss},
		{"code outside functions in a linked file", "lib/lib.toy", callsLib + "x=1\n", miss},
		{"a line added above the function", "calc/calc.toy", "# new\n" + callsCalc, miss},
		{"a line next to the function", "calc/calc.toy", callsCalc + "# new\n", miss},
		{"the module file", "toy.mod", "new\n", miss},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newCallsCheck(t)
			r.run(t)
			r.write(t, tc.file, tc.src)
			if got := r.run(t); !slices.Equal(got, tc.want) {
				t.Errorf("lines %q, want %q", got, tc.want)
			}
		})
	}
}

// The linked packages are of the tree of the run: an edit that drops an import
// takes lib out of Reach, but the run still has it (#2069). Reach is unknown
// here, as the reach key has that gap (#2184) and would give its answer.
func TestTheFunctionKeyHoldsThePackagesLinkedBeforeTheEdit(t *testing.T) {
	r := newCallsCheck(t)
	r.facts.Reach = nil
	r.run(t)
	r.write(t, "lib/lib.toy", "used() {\n\techo 9\n}\nunused() {\n\techo 2\n}\n")
	if got, want := r.run(t), []string{"miss functions add"}; !slices.Equal(got, want) {
		t.Errorf("lines %q, want %q", got, want)
	}
}

// Where it is not known what the tests depend on, the wider key counts and the
// metrics say why (#2069). The reach key has the same exceptions (#1391).
func TestPassOneMappedByWithoutTheFunctionKey(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*callsCheck)
		want   []string
	}{
		{"an adapter that names no catch", func(r *callsCheck) { k := r.k.(mapped); r.k = callsNameless{k, k, k} },
			[]string{"functions not used   the adapter does not name the test that caught a mutant", "miss reach add"}},
		{"no fact", func(r *callsCheck) { r.facts.Calls.Of = nil },
			[]string{"functions not used   it is not known what the tests could call", "miss reach add"}},
		{"no linked packages", func(r *callsCheck) { r.facts.Calls.Reach = nil },
			[]string{"functions not used   it is not known what the tests link", "miss reach add"}},
		{"the map is of another tree", func(r *callsCheck) { r.noMap = "boom" },
			[]string{"functions not used   no map: boom", "miss reach add"}},
		{"a test that the fact lacks", func(r *callsCheck) { r.facts.Calls.Of["calc"] = map[string]map[lang.Function]bool{} },
			[]string{"functions not used add  test test_add is not listed", "miss reach add"}},
		{"a test ran a function that the fact lacks", func(r *callsCheck) { r.unit.Ran = []lang.Block{{File: "lib/lib.toy", From: 5, To: 5}} },
			[]string{"functions not used add  test test_add ran function unused of lib/lib.toy, which it could not call", "miss reach add"}},
		{"a linked file does not parse", func(r *callsCheck) { r.write(t, "lib/lib.toy", "used() {\n\techo 1\n") },
			[]string{"functions not used   file lib/lib.toy does not parse", "miss reach add"}},
		{"a test ran a file that is not linked", func(r *callsCheck) { r.unit.Ran = []lang.Block{{File: "other/other.toy", From: 2, To: 2}} },
			[]string{"functions not used   test test_add ran file other/other.toy, which is not linked", "miss tree add"}},
		{"a failed unit", func(r *callsCheck) { r.unit.Failed = true },
			[]string{"functions not used   test test_add may have run or read any file", "miss tree add"}},
		{"unknown reads", func(r *callsCheck) { r.unit.Read = nil },
			[]string{"functions not used   test test_add may have run or read any file", "miss tree add"}},
		{"a listed folder", func(r *callsCheck) { r.unit.Read = &lang.Reads{Dirs: []string{"lib"}} },
			[]string{"functions not used   test test_add may have run or read any file", "miss tree add"}},
		{"a test read code", func(r *callsCheck) { r.unit.Read = &lang.Reads{Files: []string{"lib/lib.toy"}} },
			[]string{"functions not used   a test read code or a folder", "miss tree add"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newCallsCheck(t)
			tc.change(r)
			if got := r.run(t); !slices.Equal(got, tc.want) {
				t.Errorf("lines %q, want %q", got, tc.want)
			}
		})
	}
}
