package mutation

import (
	"encoding/json"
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
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// recordsBut are the reads of the mutants of report, as l parses it: reads
// has those that did not read nothing, by mutant id, nil for no record.
func recordsBut(l lang.Language, report []byte, reads map[string]*lang.Reads) map[string]*lang.Reads {
	out := nothingRead(l, report)
	for id := range out {
		if r, ok := reads[id]; ok {
			out[id] = r
		}
		if out[id] == nil {
			delete(out, id)
		}
	}
	return out
}

// reading is mapped whose mutants read reads, by mutant id (recordsBut).
type reading struct {
	mapped
	reads map[string]*lang.Reads
}

func (k reading) MutantReads(report []byte) map[string]*lang.Reads {
	return recordsBut(k, report, k.reads)
}

// noReads has a method of the name that mapped has too, at the same depth in
// recordless. So Go promotes neither, and recordless is no lang.MutantReader.
type noReads struct{}

func (noReads) MutantReads([]byte) map[string]*lang.Reads { return nil }

// recordless is mapped as an adapter that knows no reads of mutants.
type recordless struct {
	mapped
	noReads
}

// answerLines are the lines of the metrics file at path on the keys of the
// answers of pass one, each with its function: "hit reach add", "miss tree
// add" or "not used add calc/calc.toy:2 file x".
func answerLines(t *testing.T, path string) []string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	lines := []string{}
	for d := json.NewDecoder(f); d.More(); {
		var rec struct {
			Msg, Store, Key, Package, Function, Mutant, Why string
			Argv                                            []string
		}
		if err := d.Decode(&rec); err != nil {
			t.Fatal(err)
		}
		switch {
		case rec.Msg == "reach key not used":
			if rec.Package != "calc" {
				t.Errorf("a line of package %q, want calc", rec.Package)
			}
			lines = append(lines, "not used "+rec.Function+" "+rec.Mutant+" "+rec.Why)
		case rec.Store == "map pass one":
			lines = append(lines, strings.TrimPrefix(rec.Msg, "store ")+" "+rec.Key+" "+rec.Argv[2])
		}
	}
	return lines
}

// readsChecks are mapped pass ones of functions add and mul of calc, which
// reaches calc alone, on one store. Its test opens other/README, asks for
// other/LIST and starts /bin/tool.
type readsChecks struct {
	root, log string
	c         runner.Config
	seen      int // the key lines of the checks before
	unit      lang.Unit
	mapped    mapped
}

const (
	readsAdd = "calc/calc.toy:2"
	readsMul = "calc/calc.toy:5"
)

// newReadsChecks are readsChecks whose mutant of add a test catches, or no
// test does.
func newReadsChecks(t *testing.T, caught bool) *readsChecks {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // the user's cache on macOS
	add, mul := removed("calc/calc.toy", 2, "\techo $(($1 + $2))"), removed("calc/calc.toy", 5, "\techo $(($1 * $2))")
	k := mapped{
		killed:  map[string][]lang.Mutant{"add": nil, "mul": {mul}},
		escaped: map[string][]lang.Mutant{"add": {add}},
		log:     filepath.Join(t.TempDir(), "runs"),
	}
	if caught {
		k.killed["add"], k.escaped["add"] = k.escaped["add"], nil
	}
	c := runner.LoadConfig()
	c.TestTimeout, c.Cache, c.Metrics = 10*time.Second, t.TempDir(), filepath.Join(t.TempDir(), "metrics.jsonl")
	return &readsChecks{
		root: fixture.Committed(t, map[string]string{
			"calc/calc.toy":      "add() {\n\techo $(($1 + $2))\n}\nmul() {\n\techo $(($1 * $2))\n}\n",
			"calc/calc_test.toy": ". ./calc.toy\ntest_calc() {\n\tadd 2 3\n\tmul 2 3\n}\n",
			"other/other.toy":    "one() {\n\techo 1\n}\n",
			"other/README":       "one\n",
			"other/LIST":         "one\n",
			"other/DATA":         "one\n",
		}),
		log: k.log,
		c:   c,
		unit: lang.Unit{Package: "example/calc", Test: "test_calc", Read: &lang.Reads{
			Files: []string{"other/README"}, Stats: []string{"other/LIST"}, Programs: []string{"/bin/tool"},
		}},
		mapped: k,
	}
}

// check is one mapped pass one with adapter l: the key lines that it logged.
func (r *readsChecks) check(t *testing.T, l lang.Language) []string {
	t.Helper()
	r.c.Outcomes = &runner.OutcomeCache{Lang: l, Root: r.root}
	cov := lang.CoverageMap{Packages: map[string]string{"example/calc": "calc", "example/other": "other"}, Units: []lang.Unit{r.unit}}
	facts := SelectionFacts{
		Reach: map[string]map[string]bool{"calc": {"calc": true}},
		Built: map[string]bool{"calc/calc.toy": true, "other/other.toy": true},
	}
	targets := map[string]cycle.Target{"calc": {Funcs: []string{"add", "mul"}}}
	if _, problem := PassOneMappedBy(runwire.Broker, git.Adapter{}, targets, l, BoundSelection(testruntest.MapOf(cov), l, r.c, r.root, nil, facts), r.c, r.root, map[string]string{}, func(lang.Mutant) bool {
		return true
	}); problem != "" {
		t.Fatal(problem)
	}
	lines := answerLines(t, r.c.Metrics)
	defer func() { r.seen = len(lines) }()
	return lines[r.seen:]
}

// runs are the mutation runs of the checks, each with its functions.
func (r *readsChecks) runs(t *testing.T) []string {
	t.Helper()
	b, err := os.ReadFile(r.log)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Fields(string(b))
}

// A mutant can make a test read what the tests do not read without it, or its
// runs leave no record (#2068). A change of that file is not in the key of the
// reach. So the answers of its function are kept under the key of the whole
// tree: the same tree takes them, and after a change of the file the function
// runs again. The other function keeps the key of the reach. If a mutant reads
// only what the tests read, its function keeps the key of the reach too.
func TestAMutantThatReadsSomethingNewKeepsTheKeyOfTheTree(t *testing.T) {
	for _, tc := range []struct {
		name  string
		reads *lang.Reads // of the mutant of add; nil: no record
		why   string      // "": its answer has the key of the reach
	}{
		{"nothing new", &lang.Reads{Files: []string{"other/README"}, Stats: []string{"other/LIST"}, Programs: []string{"/bin/tool"}}, ""},
		{"opened what the tests ask for", &lang.Reads{Files: []string{"other/LIST"}}, ""},
		{"a file opened", &lang.Reads{Files: []string{"other/README", "other/DATA"}}, "file other/DATA"},
		{"a file asked for", &lang.Reads{Stats: []string{"other/DATA"}}, "file other/DATA"},
		{"a folder listed", &lang.Reads{Dirs: []string{"other"}}, "folder other"},
		{"a program started", &lang.Reads{Programs: []string{"/bin/tool", "/bin/new"}}, "program /bin/new"},
		{"every file", &lang.Reads{All: true}, "every file"},
		{"no record", nil, "no record"},
	} {
		for _, caught := range []bool{true, false} {
			name := tc.name + ", caught"
			if !caught {
				name = tc.name + ", not caught"
			}
			t.Run(name, func(t *testing.T) {
				r := newReadsChecks(t, caught)
				l := reading{r.mapped, map[string]*lang.Reads{readsAdd: tc.reads}}
				first, again, after := []string{"miss reach add", "miss reach mul"}, []string{"hit reach add", "hit reach mul"}, []string{"hit reach add", "hit reach mul"}
				runs := []string{"mutation+add+mul"}
				if tc.why != "" {
					notUsed := "not used add " + readsAdd + " " + tc.why
					first = append(first, notUsed)
					again[0] = "hit tree add"
					after = []string{"miss reach add", "hit reach mul", notUsed}
					runs = append(runs, "mutation+add")
				}

				if got := r.check(t, l); !slices.Equal(got, first) {
					t.Errorf("first check: %q, want %q", got, first)
				}
				if got := r.check(t, l); !slices.Equal(got, again) {
					t.Errorf("the same tree: %q, want %q", got, again)
				}
				fixture.WriteFile(t, filepath.Join(r.root, "other/DATA"), "two\n")
				if got := r.check(t, l); !slices.Equal(got, after) {
					t.Errorf("other/DATA changed: %q, want %q", got, after)
				}
				if got := r.runs(t); !slices.Equal(got, runs) {
					t.Errorf("runs %q, want %q", got, runs)
				}
			})
		}
	}
}

// An adapter that gives no reads of mutants has no record of any (#2068).
func TestAnAdapterWithoutReadsOfMutantsKeepsTheKeyOfTheTree(t *testing.T) {
	r := newReadsChecks(t, true)
	l := recordless{r.mapped, noReads{}}
	if _, ok := any(l).(lang.MutantReader); ok {
		t.Fatal("the adapter gives reads of mutants")
	}

	if got, want := r.check(t, l), []string{"miss reach add", "miss reach mul", "not used add " + readsAdd + " no record", "not used mul " + readsMul + " no record"}; !slices.Equal(got, want) {
		t.Errorf("first check: %q, want %q", got, want)
	}
	if got, want := r.check(t, l), []string{"hit tree add", "hit tree mul"}; !slices.Equal(got, want) {
		t.Errorf("the same tree: %q, want %q", got, want)
	}
}

// A mutant that does not compile ran no test, so it needs no record (#2068).
func TestAMutantThatDoesNotCompileNeedsNoRecord(t *testing.T) {
	a := answers{fresh: func(*lang.Reads) string { return "no record" }}

	if id, why := a.unfit([]detection{{Mutant: lang.Mutant{ID: "a"}, Detected: true, Unbuilt: true}}); id != "" || why != "" {
		t.Errorf("mutant %q, %q; want none", id, why)
	}
	if id, why := a.unfit([]detection{{Unbuilt: true}, {Mutant: lang.Mutant{ID: "b"}}}); id != "b" || why != "no record" {
		t.Errorf("mutant %q, %q; want b, no record", id, why)
	}
}

// The key of the reach does not name the programs that the tests start. So an
// answer under it counts only while the tests start each program that a mutant
// started (#2068). The answer of the run after that is under the key of the
// tree, and the next check takes it from there.
func TestAnAnswerCountsWhileTheTestsReadWhatItsMutantsRead(t *testing.T) {
	r := newReadsChecks(t, true)
	l := reading{r.mapped, map[string]*lang.Reads{readsAdd: {Programs: []string{"/bin/tool"}}}}
	r.check(t, l)
	r.unit.Read = &lang.Reads{Files: r.unit.Read.Files, Stats: r.unit.Read.Stats}

	got := r.check(t, l)

	if want := []string{"miss reach add", "hit reach mul", "not used add " + readsAdd + " program /bin/tool"}; !slices.Equal(got, want) {
		t.Errorf("the tests start no program now: %q, want %q", got, want)
	}
	if got, want := r.check(t, l), []string{"hit tree add", "hit reach mul"}; !slices.Equal(got, want) {
		t.Errorf("the same tree: %q, want %q", got, want)
	}
}

// A run with reruns alone stores an answer twice: from the report before them
// and from the whole one. The metrics say once why it is not under the key of
// the reach (#2068).
func TestTheMetricsSayOnceWhyTheReachKeyIsNotUsed(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"calc/calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc/calc_test.toy": "test_calc() {\n\t:\n}\n",
	})
	l := mapped{}
	c := runner.LoadConfig()
	c.TestTimeout, c.Cache, c.Metrics = 10*time.Second, t.TempDir(), filepath.Join(t.TempDir(), "metrics.jsonl")
	oc := (&runner.OutcomeCache{Lang: l, Root: root}).Start(git.Adapter{}, c)
	report := []byte("killed calc/calc.toy 2 \techo $(($1 + $2))\n")
	r := mappedRun{
		reach:     &answers{key: "reach", view: productionBut(l, func(string) bool { return false }), oc: oc, production: map[string]string{}, fresh: func(*lang.Reads) string { return "no record" }},
		argv:      func(f string) []string { return []string{"run", f} },
		survivors: l.ParseSurvivors,
		set: func(known func([]byte), parse func([]byte) ([]lang.Mutant, error), _ []string) (map[lang.Mutant]bool, string) {
			known(report)
			_, _ = parse(report) // it has no survivor
			return map[lang.Mutant]bool{}, ""
		},
	}

	if _, problem := mappedPackageOf(l, c, oc, root, "calc", []string{"add"}, "ids", map[string]string{}, map[string]string{}, func(lang.Mutant) bool { return true }, r); problem != "" {
		t.Fatal(problem)
	}

	if got, want := answerLines(t, c.Metrics), []string{"miss reach add", "not used add " + readsAdd + " no record"}; !slices.Equal(got, want) {
		t.Errorf("lines %q, want %q", got, want)
	}
}

// The joined record of two runs names each thing once, so the stored record
// does not grow with each run that reads the same (#2068).
func TestAJoinedRecordNamesEachThingOnce(t *testing.T) {
	got := joined(&lang.Reads{Files: []string{"b", "a"}}, &lang.Reads{Files: []string{"b"}})

	if want := []string{"a", "b"}; !slices.Equal(got.Files, want) {
		t.Errorf("files %q, want %q", got.Files, want)
	}
}

// sparingReads is sparing in the package calc, whose mutants read reads, by
// mutant id (recordsBut).
type sparingReads struct {
	sparing
	reads map[string]*lang.Reads
}

func (l sparingReads) PassOneFor(run lang.PassOneRun) lang.Language {
	r := l.sparing.PassOneFor(run).(printedRun)
	r.text = strings.ReplaceAll(r.text, " calc.toy ", " calc/calc.toy ")
	return r
}

func (l sparingReads) MutantReads(report []byte) map[string]*lang.Reads {
	return recordsBut(l, report, l.reads)
}

// After a run in part, an answer has mutants of that run and of runs before
// it, and a mutant that ran only against a new test has read what its earlier
// runs read too (#2068, #2135). One of them that read something new, or has no
// record, keeps the answer under the key of the tree.
func TestAnAnswerOfARunInPartHasTheReadsOfEachRun(t *testing.T) {
	const again, kept = "calc/calc.toy:2", "calc/calc.toy:3" // the mutant that runs against the new test, and one that does not run
	data := &lang.Reads{Files: []string{"other/DATA"}}
	for _, tc := range []struct {
		name          string
		first, second map[string]*lang.Reads
		mutant, why   string // after the second check; "": the key of the reach
	}{
		{"nothing new", nil, nil, "", ""},
		{"the earlier run opened a file", map[string]*lang.Reads{again: data}, nil, again, "file other/DATA"},
		{"the earlier run asked for a file", map[string]*lang.Reads{again: {Stats: []string{"other/DATA"}}}, nil, again, "file other/DATA"},
		{"the earlier run listed a folder", map[string]*lang.Reads{again: {Dirs: []string{"other"}}}, nil, again, "folder other"},
		{"the earlier run started a program", map[string]*lang.Reads{again: {Programs: []string{"/bin/new"}}}, nil, again, "program /bin/new"},
		{"the earlier run may have read every file", map[string]*lang.Reads{again: {All: true}}, nil, again, "every file"},
		{"the earlier run has no record", map[string]*lang.Reads{again: nil}, nil, again, "no record"},
		{"the new run opened a file", nil, map[string]*lang.Reads{again: data}, again, "file other/DATA"},
		{"the new run may have read every file", nil, map[string]*lang.Reads{again: {All: true}}, again, "every file"},
		{"the new run has no record", nil, map[string]*lang.Reads{again: nil}, again, "no record"},
		{"a mutant that did not run opened a file", map[string]*lang.Reads{kept: data}, nil, kept, "file other/DATA"},
		{"a mutant that did not run has no record", map[string]*lang.Reads{kept: nil}, nil, kept, "no record"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lines, runs := partReads(t, tc.first, tc.second)

			second, third := []string{"miss reach add", "hit reach sub"}, []string{"hit reach add", "hit reach sub"}
			if tc.why != "" {
				second = append(second, "not used add "+tc.mutant+" "+tc.why)
				third[0] = "hit tree add"
			}
			if want := []string{"2:test_new"}; !slices.Equal(runs, want) {
				t.Errorf("runs of the second and the third check %q, want %q", runs, want)
			}
			if !slices.Equal(lines[1], second) {
				t.Errorf("a new test: %q, want %q", lines[1], second)
			}
			if !slices.Equal(lines[2], third) {
				t.Errorf("the same tests: %q, want %q", lines[2], third)
			}
		})
	}
}

// partReads are the key lines of three mapped pass ones of add and sub, the
// last two with a new test of add, and the helper runs of those two. No test
// catches the mutant on line 2; the mutants read first in the first pass one,
// and second in the others.
func partReads(t *testing.T, first, second map[string]*lang.Reads) (lines [][]string, runs []string) {
	t.Helper()
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // the user's cache on macOS
	// toy runs the tests from the root.
	tests := strings.Replace(spareTests, "./calc.toy", "./calc/calc.toy", 1)
	root, repo := vcstest.Committed(t, map[string]string{
		"calc/calc.toy": spareCalc, "calc/calc_test.toy": tests, "other/other.toy": "one() {\n\techo 1\n}\n",
	})
	c := runner.LoadConfig()
	c.TestTimeout, c.MutationTimeout, c.PassOne, c.Cache = time.Minute, time.Minute, true, t.TempDir()
	c.Metrics = filepath.Join(t.TempDir(), "metrics")
	facts := SelectionFacts{
		Reach: map[string]map[string]bool{"calc": {"calc": true}},
		Built: map[string]bool{"calc/calc.toy": true, "other/other.toy": true},
	}
	seen := 0
	for i, reads := range []map[string]*lang.Reads{first, second, second} {
		made := []string{}
		l := cannedReads{sparingReads{sparing{caught: map[int]string{3: "test_add", 6: "test_sub"}, cut: "never", runs: &made}, reads}}
		ran := map[string][]int{"test_add": {2, 3}, "test_sub": {6}}
		files := map[string]string{}
		if i > 0 {
			ran["test_new"] = []int{2, 3}
			files["calc/calc_test.toy"] = tests + spareNew
		}
		cov := lang.CoverageMap{Packages: map[string]string{"calc": "calc", "other": "other"}}
		for _, name := range []string{"test_add", "test_new", "test_sub"} {
			u := lang.Unit{Package: "calc", Test: name, Elapsed: time.Second, CPU: time.Second, Read: &lang.Reads{}}
			for _, line := range ran[name] {
				u.Ran = append(u.Ran, lang.Block{File: "calc/calc.toy", From: line, To: line})
			}
			if len(u.Ran) > 0 {
				cov.Units = append(cov.Units, u)
			}
		}
		c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
		targets := map[string]cycle.Target{"calc": {Funcs: []string{"add", "sub"}}}
		if _, problem := PassOneMappedBy(runwire.Broker, repo, targets, l, BoundSelection(testruntest.MapOf(cov), l, c, root, files, facts), c, root, files, func(lang.Mutant) bool {
			return true
		}); problem != "" {
			t.Fatal(problem)
		}
		all := answerLines(t, c.Metrics)
		lines, seen = append(lines, all[seen:]), len(all)
		if i > 0 {
			runs = append(runs, made...)
		}
	}
	return lines, runs
}
