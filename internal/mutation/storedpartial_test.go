package mutation

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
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
)

// sparing is a waitingPassOne that names the test that caught a mutant. Its
// helper judges each mutant that todd gives it by caught, the test that
// catches it by the mutant's line, and adds each run to runs. A mutant of
// omitted is in no report; slow, a line, is timed out where todd reruns such a
// mutant alone. cut fails the runs of that Reruns kind.
type sparing struct {
	waitingPassOne
	caught  map[int]string
	omitted int
	slow    int
	cut     string
	runs    *[]string
}

func (l sparing) ParseUnits(stdout []byte) (lang.CoverageMap, error) {
	m, err := l.waitingPassOne.ParseUnits(stdout)
	for i := range m.Units {
		m.Units[i].CPU = time.Second // so that its runs take the helper
	}
	return m, err
}

func (sparing) Parts(_ []byte, n int) ([]map[string]string, error) {
	return make([]map[string]string, n), nil
}

func (sparing) Part(argv []string) []string { return argv }

func (sparing) TestsMutation(dir string, funcs, tests []string, _ time.Duration) ([]string, string) {
	return []string{"mutate", dir, strings.Join(funcs, "|"), strings.Join(tests, "|")}, "report"
}

func (l sparing) PassOneFor(run lang.PassOneRun) lang.Language {
	mutants := run.Mutants
	if run.Listing != nil {
		listed, _ := l.ParseMutation(run.Listing)
		for _, m := range listed {
			mutants = append(mutants, lang.PassOneMutant{Mutant: m, Tests: run.Tests})
		}
	}
	var names []string
	records := ""
	for _, pm := range mutants {
		tests := strings.Join(pm.Tests, "+")
		if pm.Tests == nil {
			tests = "every"
		}
		names = append(names, fmt.Sprintf("%d:%s", pm.Mutant.Line, tests))
		if run.Mutated[pm.Mutant.ID] == "" {
			names = append(names, "no mutated file")
		}
		by := l.caught[pm.Mutant.Line]
		record := func(kind, rest string) { records += fmt.Sprintf("%s calc.toy %d %s\n", kind, pm.Mutant.Line, rest) }
		switch {
		case pm.Mutant.Line == l.omitted:
		case pm.Mutant.Line == l.slow && run.Reruns == "defer":
			record("timedout", "x")
		case by != "" && (pm.Tests == nil || slices.Contains(pm.Tests, by)):
			record("killed", "x")
			record("caught", by)
		default:
			record("survived", "x")
		}
	}
	slices.Sort(names)
	*l.runs = append(*l.runs, strings.TrimSpace(strings.TrimPrefix(run.Reruns, "defer")+" "+strings.Join(names, " ")))
	if l.cut == run.Reruns {
		return resolveRun{script: "echo cut >&2; exit 3"}
	}
	return printed(records)
}

// printed is a mutation run whose report is its text.
func printed(text string) lang.Language { return printedRun{text: text} }

type printedRun struct {
	lang.Language
	text string
}

func (r printedRun) Mutation(string, []string) ([]string, string) {
	return []string{"sh", "-c", `printf %s "$1" > report`, "sh", r.text}, "report"
}

const (
	spareCalc  = "add() {\n\tx=$1\n\techo $((x + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	spareAdd   = "test_add() {\n\tadd 2 3\n}\n"
	spareMore  = "test_more() {\n\tadd 1 1\n}\n"
	spareSub   = "test_sub() {\n\tsub 3 2\n}\n"
	spareNew   = "test_new() {\n\tadd 0 0\n}\n"
	spareTests = ". ./calc.toy\n" + spareAdd + spareMore + spareSub
)

// sparePass is one mapped pass one of add (lines 2 and 3) and sub (line 6):
// ran are the lines each test ran, by default those of its function.
type sparePass struct {
	tests   string // the edited test file; "": no edit
	ran     map[string][]int
	noMap   bool // no test of the map ran a line, so each run has every test
	landed  bool // tests is of an earlier edit, so the run chooses no test for it
	oldMap  bool // the map does not know test_new, which passes
	caught  map[int]string
	omitted int
	slow    int
	cut     string
}

// spareRuns are the helper runs that each of passes made, in order on one
// store, and the lines it gave as undetected; a cut pass gives a problem.
func spareRuns(t *testing.T, passes ...sparePass) (runs [][]string, survivors [][]int, lines []sparedLine) {
	t.Helper()
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // the user's cache on macOS
	root := fixture.Committed(t, map[string]string{"calc.toy": spareCalc, "calc_test.toy": spareTests})
	c := runner.LoadConfig()
	c.TestTimeout, c.MutationTimeout, c.PassOne, c.Cache = time.Minute, time.Minute, true, t.TempDir()
	c.Metrics = filepath.Join(t.TempDir(), "metrics")
	for _, p := range passes {
		made := []string{}
		cut := p.cut
		if cut == "" {
			cut = "never"
		}
		l := sparing{caught: p.caught, omitted: p.omitted, slow: p.slow, cut: cut, runs: &made}
		facts := SelectionFacts{Map: lang.CoverageMap{Packages: map[string]string{".": "."}}}
		files := map[string]string{}
		if p.tests != "" {
			files["calc_test.toy"] = p.tests
			if !p.landed {
				facts.File, facts.Content = "calc_test.toy", p.tests
			}
		}
		facts = p.mapped(facts)
		c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
		targets := map[string]cycle.Target{".": {Funcs: []string{"add", "sub"}}}
		left, problem := PassOneMappedBy(git.Adapter{}, targets, l, NewSelection(l, c, root, facts), c, root, files, func(lang.Mutant) bool { return true })
		if (problem != "") != (p.cut != "") {
			t.Fatalf("problem %q; want one: %v", problem, p.cut != "")
		}
		on := []int{}
		for _, m := range left {
			on = append(on, m.Line)
		}
		slices.Sort(on)
		runs, survivors = append(runs, made), append(survivors, on)
	}
	return runs, survivors, sparedLines(t, c.Metrics)
}

// mapped is facts with the units of p's tests in the map.
func (p sparePass) mapped(facts SelectionFacts) SelectionFacts {
	ran := map[string][]int{"test_add": {2, 3}, "test_more": {2, 3}, "test_sub": {6}}
	if strings.Contains(p.tests, "test_new") {
		ran["test_new"] = []int{2, 3}
	}
	for name, on := range p.ran {
		ran[name] = on
	}
	for _, name := range []string{"test_add", "test_more", "test_new", "test_sub"} {
		on, ok := ran[name]
		if !ok {
			continue
		}
		if p.oldMap {
			facts.Passing = append(facts.Passing, lang.UnitID{".", name})
			if name == "test_new" {
				continue
			}
		}
		u := lang.Unit{Package: ".", Test: name, Elapsed: time.Second, CPU: time.Second}
		for _, line := range on {
			if !p.noMap {
				u.Ran = append(u.Ran, lang.Block{File: "calc.toy", From: line, To: line})
			}
		}
		facts.Map.Units = append(facts.Map.Units, u)
	}
	return facts
}

// After a test edit only the mutants that need it run (#2135): one that a
// changed test caught against its tests, one that no test caught against the
// changed and new tests only, and one without an answer against all its tests.
func TestOnlyTheMutantsThatNeedItRun(t *testing.T) {
	addEdited := strings.Replace(spareTests, "add 2 3", "add 3 2", 1)
	addGone := strings.Replace(spareTests, spareAdd, "", 1)
	added := spareTests + spareNew
	named := map[int]string{2: "test_more", 3: "test_add", 6: "test_sub"}
	open := map[int]string{3: "test_add", 6: "test_sub"} // no test catches line 2
	caughtNow := map[int]string{2: "test_new", 3: "test_add", 6: "test_sub"}
	for _, tc := range []struct {
		name          string
		first, second sparePass
		runs          []string // of the second pass
		survivors     []int    // of the second pass
	}{
		{"one naming test changed", sparePass{caught: named}, sparePass{caught: named, tests: addEdited},
			[]string{"3:test_add+test_more"}, []int{}},
		{"one naming test deleted", sparePass{caught: named}, sparePass{caught: named, tests: addGone, ran: map[string][]int{"test_add": {}}},
			[]string{"3:test_more"}, []int{3}},
		{"not caught, a new test", sparePass{caught: open}, sparePass{caught: open, tests: added},
			[]string{"2:test_new"}, []int{2}},
		{"not caught, a new test catches it", sparePass{caught: open}, sparePass{caught: caughtNow, tests: added},
			[]string{"2:test_new"}, []int{}},
		{"not caught, a changed test", sparePass{caught: open}, sparePass{caught: open, tests: strings.Replace(spareTests, "add 1 1", "add 1 2", 1)},
			[]string{"2:test_more"}, []int{2}},
		{"not caught, the new test does not run its line", sparePass{caught: open}, sparePass{caught: open, tests: added, ran: map[string][]int{"test_new": {3}}},
			[]string{"2:test_new"}, []int{2}},
		{"not caught, a changed test and a new one that the map does not know", sparePass{caught: open}, sparePass{caught: caughtNow, tests: strings.Replace(added, "add 1 1", "add 1 2", 1), oldMap: true},
			[]string{"2:test_more+test_new"}, []int{}},
		{"not caught, a changed test and a new one that does not run its line", sparePass{caught: open}, sparePass{caught: open, tests: strings.Replace(added, "add 1 1", "add 1 2", 1), ran: map[string][]int{"test_new": {3}}},
			[]string{"2:test_more"}, []int{2}},
		{"no answer", sparePass{caught: named, omitted: 2}, sparePass{caught: named, tests: addEdited},
			[]string{"2:test_add+test_more 3:test_add+test_more"}, []int{}},
		{"every test, not caught", sparePass{caught: open, noMap: true}, sparePass{caught: open, noMap: true, tests: added},
			[]string{"2:test_new"}, []int{2}},
		{"nothing left", sparePass{caught: named}, sparePass{caught: named, tests: added},
			[]string{}, []int{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runs, survivors, _ := spareRuns(t, tc.first, tc.second)
			if !slices.Equal(runs[1], tc.runs) || !slices.Equal(survivors[1], tc.survivors) {
				t.Errorf("second pass: runs %q, survivors on lines %v; want %q, %v", runs[1], survivors[1], tc.runs, tc.survivors)
			}
		})
	}
}

// No test ran add, so add alone chooses every test, the new one too, while the
// run of add and sub has only the test of sub (#2135). The mutants of add run
// against the tests of the run: only those passed without a mutant, and the
// limits of the run are only for them.
func TestAMutantRunsAgainstNoTestOutsideTheRun(t *testing.T) {
	first := sparePass{caught: map[int]string{6: "test_more"}, ran: map[string][]int{"test_add": {}, "test_more": {6}}}
	second := sparePass{
		tests:  strings.Replace(spareTests, spareMore, "", 1) + spareNew,
		landed: true,
		ran:    map[string][]int{"test_add": {}, "test_more": {}, "test_new": {}},
	}

	runs, survivors, _ := spareRuns(t, first, second)

	if want := []string{"2:test_sub 3:test_sub 6:test_sub"}; !slices.Equal(runs[1], want) || !slices.Equal(survivors[1], []int{2, 3, 6}) {
		t.Errorf("runs %q, survivors on lines %v; want %q, [2 3 6]", runs[1], survivors[1], want)
	}
}

// A unit that failed while it was mapped covers every line, but no function
// chooses it, so the run did not check it without a mutant (#2135). A mutant
// that needs a test outside the run does not run against that unit's test.
func TestAMutantRunsAgainstNoFailedUnitOutsideTheRun(t *testing.T) {
	root := t.TempDir()
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), spareCalc)
	slow := lang.Unit{Package: ".", Test: "test_slow", Failed: true}
	old := lang.Unit{Package: ".", Test: "test_old", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}}}
	for _, units := range [][]lang.Unit{{old, slow}, {slow}} {
		pl := helperRun{
			tests: []string{"test_old"}, selected: true,
			cov:    lang.CoverageMap{Packages: map[string]string{".": "."}, Units: units},
			spared: spared{only: map[string][]string{"calc.toy:2": {"test_new"}}},
		}

		por, problem := helperRunOf(git.Adapter{}, sparing{}, runner.Config{}, root, ".", nil, []byte("killed calc.toy 2 \tx=$1\n"), pl)

		if problem != "" || len(por.Mutants) != 1 || !slices.Equal(por.Mutants[0].Tests, []string{"test_old"}) {
			t.Errorf("%d units: problem %q, mutants %+v; want one against test_old", len(units), problem, por.Mutants)
		}
	}
}

// A new test counts as known to the map only by a unit of its own package
// (#2135): a test of that name elsewhere is another test. A unit of a data set
// makes its test known.
func TestTheMapKnowsATestByItsOwnPackage(t *testing.T) {
	root := t.TempDir()
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), spareCalc)
	at := func(line int) []lang.Block { return []lang.Block{{File: "calc.toy", From: line, To: line}} }
	for _, tc := range []struct {
		name string
		unit lang.Unit
		want []string
	}{
		{"of another package", lang.Unit{Package: "q", Test: "test_new"}, []string{"test_old", "test_new"}},
		{"of its own", lang.Unit{Package: ".", Test: "test_new", Ran: at(3)}, []string{"test_old"}},
		{"of its data set", lang.Unit{Package: ".", Test: "test_new/a", Ran: at(3)}, []string{"test_old"}},
	} {
		tests := []string{"test_new", "test_old"}
		pl := helperRun{
			tests: tests, selected: true,
			cov: lang.CoverageMap{
				Packages: map[string]string{".": ".", "q": "q"},
				Units:    []lang.Unit{{Package: ".", Test: "test_old", Ran: at(2)}, tc.unit},
			},
			spared: spared{only: map[string][]string{"calc.toy:2": tests}},
		}

		por, problem := helperRunOf(git.Adapter{}, sparing{}, runner.Config{}, root, ".", nil, []byte("killed calc.toy 2 \tx=$1\n"), pl)

		if problem != "" || len(por.Mutants) != 1 || !slices.Equal(por.Mutants[0].Tests, tc.want) {
			t.Errorf("%s: problem %q, mutants %+v; want one against %q", tc.name, problem, por.Mutants, tc.want)
		}
	}
}

// illegible is an adapter that cannot read a listing.
type illegible struct{ lang.Language }

func (illegible) ParseMutation([]byte) ([]lang.Mutant, error) {
	return nil, errors.New("a mutant without a diff")
}

// A listing that does not read is a problem, and no run without a mutant
// (#2135, Q101).
func TestAListingThatDoesNotReadIsAProblem(t *testing.T) {
	_, problem := helperRunOf(git.Adapter{}, illegible{}, runner.Config{}, t.TempDir(), ".", nil, []byte("listing"), helperRun{})

	if want := "todd could not read the mutation listing (a mutant without a diff)"; problem != want {
		t.Errorf("problem %q, want %q", problem, want)
	}
}

// After a partial run the stored answer has the kept and the new results
// (#2135): a third pass with the same tests runs nothing and gives the same
// survivors, and one with another change runs only what that change needs.
func TestAPartialRunStoresTheKeptAndTheNewResults(t *testing.T) {
	open := map[int]string{3: "test_add", 6: "test_sub"}
	added := spareTests + spareNew
	second := sparePass{caught: open, tests: added}
	third := sparePass{caught: open, tests: strings.Replace(added, "add 0 0", "add 0 1", 1)}

	runs, survivors, _ := spareRuns(t, sparePass{caught: open}, second, second, third)

	if len(runs[2]) != 0 || !slices.Equal(survivors[2], []int{2}) {
		t.Errorf("the same tests again: runs %q, survivors on lines %v; want none, [2]", runs[2], survivors[2])
	}
	if !slices.Equal(runs[3], []string{"2:test_new"}) || !slices.Equal(survivors[3], []int{2}) {
		t.Errorf("the new test changed: runs %q, survivors on lines %v; want 2:test_new, [2]", runs[3], survivors[3])
	}
}

// A mutant of a partial run that times out runs again alone, against the
// same tests (#2135). The run is cut there: the answers of the finished
// functions have their kept results too, and the next pass runs only the
// timed-out mutant again.
func TestAPartialRunWithATimeout(t *testing.T) {
	none := map[int]string{3: "test_add"} // no test catches lines 2 and 6
	added := strings.Replace(spareTests+spareNew, "add 0 0", "add 0 0\n\tsub 0 0", 1)
	ran := map[string][]int{"test_new": {2, 3, 6}}
	first := sparePass{caught: none}
	ends := sparePass{caught: none, tests: added, ran: ran, slow: 6}
	cut := ends
	cut.cut = "alone"

	runs, survivors, _ := spareRuns(t, first, cut, ends)

	if want := []string{"2:test_new 6:test_new", "alone 6:test_new"}; !slices.Equal(runs[1], want) {
		t.Errorf("runs of the cut pass %q, want %q", runs[1], want)
	}
	if want := []string{"6:test_new", "alone 6:test_new"}; !slices.Equal(runs[2], want) || !slices.Equal(survivors[2], []int{2, 6}) {
		t.Errorf("after it: runs %q, survivors on lines %v; want %q, [2 6]", runs[2], survivors[2], want)
	}
}

// A partial run that is cut loses no kept answer (#2135): the next pass
// makes the same partial run.
func TestACutPartialRunLosesNoKeptAnswer(t *testing.T) {
	open := map[int]string{3: "test_add", 6: "test_sub"}
	ends := sparePass{caught: open, tests: spareTests + spareNew}
	cut := ends
	cut.cut = "defer"

	runs, survivors, _ := spareRuns(t, sparePass{caught: open}, cut, ends)

	if want := []string{"2:test_new"}; !slices.Equal(runs[1], want) || !slices.Equal(runs[2], want) || !slices.Equal(survivors[2], []int{2}) {
		t.Errorf("runs %q, then %q, survivors on lines %v; want %q twice, [2]", runs[1], runs[2], survivors[2], want)
	}
}

// sparedLine is a "detection map" line of the metrics file with the count of
// the mutants that ran against the changed and new tests only (#2135).
type sparedLine struct{ Kept, Again, NewOnly int }

func sparedLines(t *testing.T, path string) []sparedLine {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var lines []sparedLine
	for d := json.NewDecoder(bytes.NewReader(b)); d.More(); {
		var rec struct {
			Msg string
			sparedLine
		}
		if err := d.Decode(&rec); err != nil {
			t.Fatal(err)
		}
		if rec.Msg == "detection map" {
			lines = append(lines, rec.sparedLine)
		}
	}
	return lines
}

// The metrics count the kept mutants of a function that runs in part, those
// that run again and those that run against new tests only (#2135).
func TestDetectionMapLineOfAPartialRun(t *testing.T) {
	open := map[int]string{3: "test_add", 6: "test_sub"}
	addEdited := strings.Replace(spareTests, "add 2 3", "add 3 2", 1)

	_, _, lines := spareRuns(t, sparePass{caught: open}, sparePass{caught: open, tests: addEdited})

	if want := []sparedLine{{0, 0, 0}, {1, 1, 1}}; !slices.Equal(lines, want) {
		t.Errorf("detection map lines %v, want %v", lines, want)
	}
}

// filed is ided whose mutation run logs a line to log and reports the text
// of the file report. It has no pass-one helper.
type filed struct {
	ided
	log, report string
}

func (k filed) Mutation(string, []string) ([]string, string) {
	return []string{"sh", "-c", `echo run >> "$1"; cat "$2" > report`, "sh", k.log, k.report}, "report"
}

// An adapter without a helper runs the function whole (#2135): the run
// judges a mutant with a kept answer too, and its verdict counts.
func TestAnAdapterWithoutAHelperRunsTheFunctionWhole(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // the user's cache on macOS
	root := fixture.Committed(t, map[string]string{"calc.toy": spareCalc, "calc_test.toy": spareTests})
	dir := t.TempDir()
	k := filed{log: filepath.Join(dir, "log"), report: filepath.Join(dir, "report")}
	c := runner.LoadConfig()
	c.TestTimeout, c.PassOne, c.Cache = 10*time.Second, true, t.TempDir()
	var got [][]int
	for _, p := range []struct{ report, tests string }{
		{"survived calc.toy 2 x\nkilled calc.toy 3 x\ncaught calc.toy 3 test_add\n", spareTests},
		{"survived calc.toy 2 x\nsurvived calc.toy 3 x\n", spareTests + spareNew},
	} {
		fixture.WriteFile(t, k.report, p.report)
		c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
		left, problem := PassOneMappedBy(git.Adapter{}, map[string]cycle.Target{".": {Funcs: []string{"add"}}}, k, plainSelection(k, c, root), c, root, map[string]string{"calc_test.toy": p.tests}, func(lang.Mutant) bool { return true })
		if problem != "" {
			t.Fatal(problem)
		}
		var lines []int
		for _, m := range left {
			lines = append(lines, m.Line)
		}
		slices.Sort(lines)
		got = append(got, lines)
	}
	b, _ := os.ReadFile(k.log)
	if n := strings.Count(string(b), "run\n"); n != 2 || !slices.Equal(got[0], []int{2}) || !slices.Equal(got[1], []int{2, 3}) {
		t.Errorf("%d runs, survivors on lines %v; want 2 runs, [2] and [2 3]", n, got)
	}
}

// With no mutant left to run, the helper does not start (#2135).
func TestARunWithoutAMutantStartsNoHelper(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // the user's cache on macOS
	root := fixture.Committed(t, map[string]string{"calc.toy": spareCalc, "calc_test.toy": spareTests})
	made := []string{}
	l := sparing{cut: "never", runs: &made}
	c := runner.LoadConfig()
	c.TestTimeout, c.MutationTimeout, c.PassOne = time.Minute, time.Minute, true
	sp := spared{kept: map[string]bool{"calc.toy:6": true}}

	set, problem := setBySparing(sp, nil, runner.Maps(git.Adapter{}, l, c), git.Adapter{}, l, plainSelection(l, c, root), c, l.ParseSurvivors, root, ".", nil, []string{"sub"})

	if len(set) != 0 || problem != "" || len(made) != 0 {
		t.Errorf("set %v, problem %q, runs %q; want none", set, problem, made)
	}
}
