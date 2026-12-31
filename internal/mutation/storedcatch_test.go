package mutation

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// catching is ided whose mutation run logs a line to log and reports
// records, toy's. flag stands for the mutator's own text in the argv. A run
// of some tests carries their names.
type catching struct {
	ided
	records, flag, log string
}

func (k catching) Mutation(string, []string) ([]string, string) {
	return []string{"sh", "-c", `echo run >> "$1"; printf %s "$2" > report`, k.flag, k.log, k.records}, "report"
}

func (k catching) TestsMutation(dir string, funcs, tests []string, _ time.Duration) ([]string, string) {
	argv, report := k.Mutation(dir, funcs)
	return append(argv, "--run="+strings.Join(tests, "|")), report
}

// nameless is catching without the names of the tests that caught a mutant.
type nameless struct {
	lang.Language
	k catching
}

func (n nameless) Fingerprint() []string { return n.k.Fingerprint() }

func (n nameless) TestIDs(pkg, testOnly []lang.Shape) map[string]string {
	return n.k.TestIDs(pkg, testOnly)
}

func (n nameless) TestsMutation(dir string, funcs, tests []string, limit time.Duration) ([]string, string) {
	return n.k.TestsMutation(dir, funcs, tests, limit)
}

const (
	catchCalc  = "add() {\n\tx=$1\n\techo $(($1 + $2))\n}\n"
	catchAdd   = "test_add() {\n\tcheck \"$(add 2 3)\" 5\n}\n"
	catchMore  = "test_more() {\n\tadd 1 1\n}\n"
	catchCheck = "check() {\n\t[ \"$1\" = \"$2\" ]\n}\n"
	catchTests = ". ./calc.toy\n" + catchCheck + catchAdd + catchMore

	caughtByAdd  = "killed calc.toy 3 \techo $(($1 + $2))\ncaught calc.toy 3 test_add\n"
	caughtNoName = "killed calc.toy 3 \techo $(($1 + $2))\n"
	notCaught    = "survived calc.toy 2 \tx=$1\n"
)

// catchPass is one mapped pass one of add. The zero value has the tree's
// tests and code, and a map in which test_add and test_more ran add.
type catchPass struct {
	tests, calc string        // the edited file's text; "": no edit
	ran         []string      // the tests of the map that ran add
	ranNone     bool          // no test of the map ran add
	passing     []lang.UnitID // nil: every test may run
	flag        string
}

// catchRuns are the mutation runs each of passes made, in order on one
// store, with l's language for a pass. Each pass gives as undetected the
// lines survivors.
func catchRuns(t *testing.T, l func(catching) lang.Language, records string, survivors []int, passes ...catchPass) []int {
	t.Helper()
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": catchCalc, "calc_test.toy": catchTests})
	log := filepath.Join(t.TempDir(), "runs")
	c := runner.LoadConfig()
	c.TestTimeout, c.Cache = 10*time.Second, t.TempDir()
	var runs []int
	before := 0
	for _, p := range passes {
		k := l(catching{records: records, flag: p.flag, log: log})
		cov := lang.CoverageMap{Packages: map[string]string{".": "."}}
		facts := SelectionFacts{Passing: p.passing}
		files := map[string]string{}
		for file, text := range map[string]string{"calc.toy": p.calc, "calc_test.toy": p.tests} {
			if text != "" {
				files[file], facts.File, facts.Content = text, file, text
			}
		}
		ran := p.ran
		if ran == nil {
			ran = []string{"test_add", "test_more"}
		}
		for _, name := range ran {
			u := lang.Unit{Package: ".", Test: name, Elapsed: time.Second}
			if !p.ranNone {
				u.Ran = []lang.Block{{File: "calc.toy", From: 1, To: 4}}
			}
			cov.Units = append(cov.Units, u)
		}
		c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
		left, problem := PassOneMappedBy(runwire.Broker, git.Adapter{}, map[string]cycle.Target{".": {Funcs: []string{"add"}}}, k, BoundSelection(testruntest.MapOf(cov), k, c, root, files, facts), c, root, files, func(lang.Mutant) bool {
			return true
		})
		var lines []int
		for _, m := range left {
			lines = append(lines, m.Line)
		}
		if problem != "" || !slices.Equal(lines, survivors) {
			t.Fatalf("problem %q, survivors on lines %v; want none, lines %v", problem, lines, survivors)
		}
		b, _ := os.ReadFile(log)
		n := strings.Count(string(b), "run\n")
		runs = append(runs, n-before)
		before = n
	}
	return runs
}

func units(names ...string) []lang.UnitID {
	ids := []lang.UnitID{}
	for _, n := range names {
		ids = append(ids, lang.UnitID{".", n})
	}
	return ids
}

// A stored answer holds which test caught each mutant (#2133): the next
// pass one runs the function only if one of its mutants has to run. A mutant
// caught by a test has to if that test does not run now, or changed; one
// caught by no named test, if the tests are not the same; one not caught, if
// a test is new or changed; one that does not compile never.
func TestStoredCatchHolds(t *testing.T) {
	moreEdited := strings.Replace(catchTests, "add 1 1", "add 1 2", 1)
	addEdited := strings.Replace(catchTests, "add 2 3", "add 3 2", 1)
	added := catchTests + "test_new() {\n\tadd 0 0\n}\n"
	three := []string{"test_add", "test_more", "test_new"}
	onlyAdd := ". ./calc.toy\n" + catchCheck + catchAdd
	both := units("test_add", "test_more")
	elsewhere := append(units("test_add", "test_more"), lang.UnitID{"unmapped", "test_far"})
	// A check of a removal is told which tests pass (#1028): the deleted one is none of them.
	moreGone := catchPass{tests: onlyAdd, ran: []string{"test_add"}, passing: units("test_add")}
	addGone := catchPass{tests: ". ./calc.toy\n" + catchCheck + catchMore, ran: []string{"test_more"}, passing: units("test_more")}
	for _, tc := range []struct {
		name          string
		records       string
		survivors     []int
		first, second catchPass
		runs          int // of the second pass
	}{
		{"no edit", caughtByAdd, nil, catchPass{}, catchPass{}, 0},
		{"another test changed", caughtByAdd, nil, catchPass{}, catchPass{tests: moreEdited}, 0},
		{"another test deleted", caughtByAdd, nil, catchPass{passing: both}, moreGone, 0},
		{"a new test", caughtByAdd, nil, catchPass{}, catchPass{tests: added, ran: three}, 0},
		{"the naming test changed", caughtByAdd, nil, catchPass{}, catchPass{tests: addEdited}, 1},
		{"the naming test deleted", caughtByAdd, nil, catchPass{passing: both}, addGone, 1},
		{"a helper of the naming test changed", caughtByAdd, nil, catchPass{}, catchPass{tests: strings.Replace(catchTests, "[ \"$1\" = \"$2\" ]", ":", 1)}, 1},
		{"a comment in the naming test", caughtByAdd, nil, catchPass{}, catchPass{tests: strings.Replace(catchTests, "\tcheck", "\t# the sum\n\tcheck", 1)}, 0},
		{"the naming test may not run", caughtByAdd, nil, catchPass{passing: units("test_add", "test_more")}, catchPass{passing: units("test_more")}, 1},
		{"another test may not run", caughtByAdd, nil, catchPass{passing: units("test_add", "test_more")}, catchPass{passing: units("test_add")}, 0},

		{"not caught, no edit", notCaught, []int{2}, catchPass{}, catchPass{}, 0},
		{"not caught, a new test", notCaught, []int{2}, catchPass{}, catchPass{tests: added, ran: three}, 1},
		{"not caught, a test changed", notCaught, []int{2}, catchPass{}, catchPass{tests: moreEdited}, 1},
		{"not caught, a test deleted", notCaught, []int{2}, catchPass{passing: both}, moreGone, 0},

		{"no name, no edit", caughtNoName, nil, catchPass{}, catchPass{}, 0},
		{"no name, a test changed", caughtNoName, nil, catchPass{}, catchPass{tests: moreEdited}, 1},
		{"no name, a test deleted", caughtNoName, nil, catchPass{passing: both}, moreGone, 1},

		{"one mutant has to run, the first has not", caughtByAdd + notCaught, []int{2}, catchPass{}, catchPass{tests: added, ran: three}, 1},
		{"no mutant has to run", caughtByAdd + notCaught, []int{2}, catchPass{passing: both}, moreGone, 0},
		{"no mutant compiles", "", nil, catchPass{}, catchPass{tests: addEdited}, 0},

		{"a production line changed", caughtByAdd, nil, catchPass{}, catchPass{calc: strings.Replace(catchCalc, "$1 + $2", "$2 + $1", 1)}, 1},
		{"another mutator", caughtByAdd, nil, catchPass{flag: "one"}, catchPass{flag: "two"}, 1},

		{"every test, another changed", caughtByAdd, nil, catchPass{ranNone: true}, catchPass{ranNone: true, tests: moreEdited}, 0},
		{"every test, not caught, one changed", notCaught, []int{2}, catchPass{ranNone: true}, catchPass{ranNone: true, tests: moreEdited}, 1},
		{"every passing test, one passes no more", caughtNoName, nil, catchPass{ranNone: true, passing: units("test_add", "test_more")}, catchPass{ranNone: true, passing: units("test_add")}, 1},
		{"every test, then only the passing ones", caughtNoName, nil, catchPass{ranNone: true}, catchPass{ranNone: true, passing: units("test_add")}, 1},

		{"a test without an id", caughtByAdd, nil, catchPass{passing: elsewhere}, catchPass{passing: elsewhere, tests: moreEdited}, 1},
		{"a test without an id, then none", caughtByAdd, nil, catchPass{passing: elsewhere}, catchPass{passing: both}, 1},
		{"a test without an id, later", caughtByAdd, nil, catchPass{passing: both}, catchPass{passing: elsewhere}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			named := func(k catching) lang.Language { return k }
			if got := catchRuns(t, named, tc.records, tc.survivors, tc.first, tc.second); !slices.Equal(got, []int{1, tc.runs}) {
				t.Errorf("mutation runs per pass %v, want %v", got, []int{1, tc.runs})
			}
		})
	}
}

// An answer that does not hold is replaced (#2133): the next pass one with
// the naming test as edited takes the new answer, and one with it as before
// runs again. Another test changes in each of the two, so the report stored
// for a whole tree (Q74) does not answer.
func TestStoredCatchIsReplaced(t *testing.T) {
	named := func(k catching) lang.Language { return k }
	edited := strings.Replace(catchTests, "add 2 3", "add 3 2", 1)
	also := catchPass{tests: strings.Replace(edited, "add 1 1", "add 1 2", 1)}
	undone := catchPass{tests: strings.Replace(catchTests, "add 1 1", "add 1 2", 1)}
	if got, want := catchRuns(t, named, caughtByAdd, nil, catchPass{}, catchPass{tests: edited}, also, undone), []int{1, 1, 0, 1}; !slices.Equal(got, want) {
		t.Errorf("mutation runs per pass %v, want %v", got, want)
	}
}

// The first pass one runs add and mul in one run, with the tests of both. No
// named test caught add's mutant, so test_mul, which add does not choose, may
// have: add runs again, alone, and that answer is kept (#2133).
func TestStoredCatchOfARunForTwoFunctions(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      catchCalc + "mul() {\n\techo $(($1 * $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\n" + catchCheck + catchAdd + "test_mul() {\n\tcheck \"$(mul 2 3)\" 6\n}\n",
	})
	k := catching{records: caughtNoName, log: filepath.Join(t.TempDir(), "runs")}
	c := runner.LoadConfig()
	c.TestTimeout, c.Cache = 10*time.Second, t.TempDir()
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_add", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 1, To: 4}}},
		{Package: ".", Test: "test_mul", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 5, To: 7}}},
	}}
	var got []int
	for range 3 {
		c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
		_, problem := PassOneMappedBy(runwire.Broker, git.Adapter{}, map[string]cycle.Target{".": {Funcs: []string{"add", "mul"}}}, k, BoundSelection(testruntest.MapOf(cov), k, c, root, nil, SelectionFacts{}), c, root, nil, func(lang.Mutant) bool {
			return true
		})
		if problem != "" {
			t.Fatal(problem)
		}
		b, _ := os.ReadFile(k.log)
		got = append(got, strings.Count(string(b), "run\n"))
	}
	if want := []int{1, 2, 2}; !slices.Equal(got, want) {
		t.Errorf("mutation runs after each pass %v, want %v", got, want)
	}
}

// An adapter that names no test keeps the ids and the choice of its tests in
// the key (#2133): any edit of a test runs the function, and the edit undone
// takes the first answer again.
func TestStoredAnswerWithoutNamesIsKeyedOnTheTests(t *testing.T) {
	l := func(k catching) lang.Language { return nameless{k, k} }
	edited := catchPass{tests: strings.Replace(catchTests, "add 1 1", "add 1 2", 1)}
	deleted := catchPass{tests: ". ./calc.toy\n" + catchCheck + catchAdd, ran: []string{"test_add"}}
	if got, want := catchRuns(t, l, caughtByAdd+notCaught, []int{2}, catchPass{}, catchPass{}, edited, deleted, catchPass{}), []int{1, 0, 1, 1, 0}; !slices.Equal(got, want) {
		t.Errorf("mutation runs per pass %v, want %v", got, want)
	}
}
