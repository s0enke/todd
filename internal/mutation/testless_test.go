package mutation

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
	"github.com/s0enke/todd/internal/vcs"
)

// neverCrossing is toy as a lang.CrossTester that names no other package.
type neverCrossing struct{ toy.Toy }

func (neverCrossing) MutationRuns(string, string) bool { return false }

// testlessCov is the map of a tree where only e2e has a test.
func testlessCov() lang.CoverageMap {
	return lang.CoverageMap{
		Packages: map[string]string{"calc": "calc", "e2e": "e2e"},
		Units:    []lang.Unit{{Package: "e2e", Test: "test_e2e", Ran: []lang.Block{{File: "calc/calc.toy", From: 2, To: 3}}}},
	}
}

// A package provably has no test (#2130) if the map of the tree has no unit
// of it, that tree has no test file of it, and the language runs only the
// tests of the package itself. If one condition does not hold, or if todd
// cannot read the dir, it counts as a package with tests.
func TestTestless(t *testing.T) {
	const testFile = "test_add() {\n\t:\n}\n"
	own := testlessCov()
	own.Units = append(own.Units, lang.Unit{Package: "calc", Test: "test_add"})
	failed := testrun.MapA{Problem: "the coverage run failed (exit 1)"}
	for name, c := range map[string]struct {
		l         lang.Language     // toy, if nil
		pkg       string            // calc, if empty
		disk      map[string]string // besides calc/calc.toy
		files     map[string]string // the run's
		m         testrun.MapA
		lastGreen lang.CoverageMap
		want      bool
	}{
		"no test":                                {m: testrun.MapA{Map: testlessCov()}, want: true},
		"the run removes its test file":          {m: testrun.MapA{Map: testlessCov()}, disk: map[string]string{"calc/calc_test.toy": testFile}, files: map[string]string{"./calc/calc_test.toy": runner.Removed}, want: true},
		"the run's test file is of another":      {m: testrun.MapA{Map: testlessCov()}, files: map[string]string{"e2e/more_test.toy": testFile, "calc/sub/sub_test.toy": testFile}, want: true},
		"the run changes its production file":    {m: testrun.MapA{Map: testlessCov()}, files: map[string]string{"calc/calc.toy": "add() {\n\techo 5\n}\n"}, want: true},
		"no map":                                 {m: failed},
		"no map, the last green's stands in":     {m: failed, lastGreen: testlessCov()},
		"a unit in the map":                      {m: testrun.MapA{Map: own}},
		"a test file on disk":                    {m: testrun.MapA{Map: testlessCov()}, disk: map[string]string{"calc/calc_test.toy": testFile}},
		"the run adds the first test file":       {m: testrun.MapA{Map: testlessCov()}, files: map[string]string{"calc/calc_test.toy": testFile}},
		"the run changes the test file":          {m: testrun.MapA{Map: testlessCov()}, disk: map[string]string{"calc/calc_test.toy": testFile}, files: map[string]string{"calc/calc_test.toy": testFile + "# more\n"}},
		"the run removes one of two test files":  {m: testrun.MapA{Map: testlessCov()}, disk: map[string]string{"calc/a_test.toy": testFile, "calc/b_test.toy": testFile}, files: map[string]string{"calc/a_test.toy": runner.Removed}},
		"a dir that cannot be read":              {m: testrun.MapA{Map: testlessCov()}, pkg: "gone"},
		"a CrossTester":                          {m: testrun.MapA{Map: testlessCov()}, l: crossTesting{}},
		"a CrossTester that names no package":    {m: testrun.MapA{Map: testlessCov()}, l: neverCrossing{}},
		"a CrossTester, and a map without units": {l: crossTesting{}},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			fixture.WriteFile(t, filepath.Join(root, "calc/calc.toy"), "add() {\n\techo $(($1 + $2))\n}\n")
			for f, src := range c.disk {
				fixture.WriteFile(t, filepath.Join(root, f), src)
			}
			l, pkg := c.l, c.pkg
			if l == nil {
				l = toy.Toy{}
			}
			if pkg == "" {
				pkg = "calc"
			}
			s := BoundSelection(&testruntest.Maps{A: c.m}, l, runner.Config{TestTimeout: time.Minute}, root, c.files, SelectionFacts{LastGreen: c.lastGreen})

			if got := s.testless(l, pkg); got != c.want {
				t.Errorf("testless: %v, want %v", got, c.want)
			}
		})
	}
}

// checking is a toy with test ids and a pass-one helper. list and check are
// the scripts of the listing and of the helper. If they are empty, the listing
// has the lines 2 and 3 of calc/calc.toy, and the helper takes out line 3 as
// one that does not compile. A report "bad" does not parse. unknown is why the
// helper cannot tell what compiles. runs gets each run of the helper.
type checking struct {
	ided
	list, check string
	unknown     string
	runs        *[]lang.PassOneRun
}

func (l checking) MutantList(string, []string) ([]string, string) {
	script := l.list
	if script == "" {
		script = `printf 'killed calc/calc.toy 2 \tx=$1\nkilled calc/calc.toy 3 \techo $((x + $2))\n' > report`
	}
	return []string{"sh", "-c", script}, "report"
}

func (l checking) ParseMutation(b []byte) ([]lang.Mutant, error) {
	if string(b) == "bad" {
		return nil, errors.New("bad")
	}
	return l.ided.ParseMutation(b)
}

func (l checking) ParseSurvivors(b []byte) ([]lang.Mutant, error) {
	if string(b) == "bad" {
		return nil, errors.New("bad")
	}
	return l.ided.ParseSurvivors(b)
}

func (l checking) PassOneFor(run lang.PassOneRun) lang.Language {
	*l.runs = append(*l.runs, run)
	script := l.check
	if script == "" {
		script = `printf 'survived calc/calc.toy 2 \tx=$1\n' > report`
	}
	return resolveRun{script: script}
}

func (l checking) PassOneStats([]byte) lang.PassOneStats {
	return lang.PassOneStats{TypeCheckProblem: l.unknown}
}

func (checking) PassOneFingerprint() string { return "fp" }

// checkingRoot is a tree where only e2e tests calc.
func checkingRoot(t *testing.T) string {
	t.Helper()
	return fixture.Committed(t, map[string]string{
		"calc/calc.toy":    "add() {\n\tx=$1\n\techo $((x + $2))\n}\n",
		"e2e/e2e_test.toy": ". ./calc/calc.toy\ntest_e2e() {\n\t[ \"$(add 1 2)\" = 3 ]\n}\n",
	})
}

// checkingConfig has the pass-one helper on, a store and a metrics file.
func checkingConfig(t *testing.T, l lang.Language, root string) runner.Config {
	t.Helper()
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, PassOne: true, Cache: t.TempDir()}
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")
	c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
	return c
}

// passOneForm is PassOneBy or PassOneMappedBy.
type passOneForm = func(vcs.VCS, map[string]cycle.Target, lang.Language, Selection, runner.Config, string, map[string]string, func(lang.Mutant) bool) ([]lang.Mutant, string)

// checkingPassOne is the pass one of form by on calc's add.
func checkingPassOne(by passOneForm, l lang.Language, c runner.Config, root string) ([]lang.Mutant, string) {
	s := BoundSelection(testruntest.MapOf(testlessCov()), l, c, root, nil, SelectionFacts{})
	targets := map[string]cycle.Target{"calc": {Funcs: []string{"add"}}}
	return by(git.Adapter{}, targets, l, s, c, root, map[string]string{}, func(lang.Mutant) bool { return true })
}

// plannedPaths are the paths of the planned runs that heard has.
func plannedPaths(t *testing.T, heard *domaineventtest.Memory) string {
	t.Helper()
	var out []string
	for _, run := range plannedRuns(t, heard) {
		out = append(out, run.Path)
	}
	return strings.Join(out, " ")
}

// Pass one lists the mutants of a package without tests (#2130). The helper
// only checks them, and those that compile go on to pass two. The same
// question again takes the stored report. It is so with the detection map too.
func TestPassOneChecksTheMutantsOfAPackageWithoutTests(t *testing.T) {
	for name, by := range map[string]passOneForm{"PassOneBy": formPassOneBy, "PassOneMappedBy": formPassOneMappedBy} {
		t.Run(name, func(t *testing.T) {
			root := checkingRoot(t)
			var runs []lang.PassOneRun
			l := checking{runs: &runs}
			c := checkingConfig(t, l, root)
			var heard domaineventtest.Memory
			c.Events = &heard

			for i := range 2 {
				left, problem := checkingPassOne(by, l, c, root)

				planned := plannedRuns(t, &heard)
				if problem != "" || !slices.Equal(lineNumbers(left), []int{2}) || len(planned) != i+1 || planned[i].Path != "listing" || planned[i].Stored != i {
					t.Errorf("run %d: survivors on lines %v, problem %q, planned runs %+v; want line 2, listed", i, lineNumbers(left), problem, planned)
				}
			}
			if len(runs) != 1 || !runs[0].CheckOnly || len(runs[0].Mutated) != 2 || len(runs[0].Listing) == 0 {
				t.Errorf("runs of the helper: %+v; want one that checks both mutants", runs)
			}
			if stats := eventsOf[domainevent.PassOneStatsRead](&heard); len(stats) != 1 || stats[0].Package != "calc" {
				t.Errorf("PassOneStatsRead events %+v, want one for calc", stats)
			}
		})
	}
}

// Without a check that can tell which mutants compile, the package runs as
// any other (#2130): through the wrapper, and each mutant survives.
func TestPassOneRunsAPackageWithoutTestsItCannotCheck(t *testing.T) {
	var runs []lang.PassOneRun
	for name, c := range map[string]struct {
		l     lang.Language
		off   bool // the pass-one helper
		paths string
	}{
		"the check cannot tell": {l: checking{runs: &runs, unknown: "go/types rejects it"}, paths: "listing wrapper"},
		"the helper is off":     {l: checking{runs: &runs}, off: true, paths: "wrapper"},
		"no helper":             {l: ided{}, paths: "wrapper"},
	} {
		t.Run(name, func(t *testing.T) {
			root := checkingRoot(t)
			cfg := checkingConfig(t, c.l, root)
			cfg.PassOne = !c.off
			var heard domaineventtest.Memory
			cfg.Events = &heard

			left, problem := checkingPassOne(formPassOneBy, c.l, cfg, root)

			lines, paths := lineNumbers(left), plannedPaths(t, &heard)
			slices.Sort(lines)
			if problem != "" || !slices.Equal(lines, []int{2, 3}) || paths != c.paths {
				t.Errorf("survivors on lines %v, problem %q, paths %q; want lines 2 and 3, %q", lines, problem, paths, c.paths)
			}
		})
	}
}

// A listing or a check that fails is a problem (#2130), as a failed mutation
// run is. The package does not run in another way.
func TestPassOneCheckThatFailsIsAProblem(t *testing.T) {
	const bad = "printf bad > report"
	for name, c := range map[string]struct {
		list, check string
		runs        int // of the helper
		want        string
	}{
		"the listing fails":          {list: "exit 3", want: "(exit 3)"},
		"the listing does not parse": {list: bad, want: "mutation listing"},
		"the check fails":            {check: "exit 4", runs: 1, want: "(exit 4)"},
		"its report does not parse":  {check: bad, runs: 1, want: "mutation report"},
	} {
		t.Run(name, func(t *testing.T) {
			root := checkingRoot(t)
			var runs []lang.PassOneRun
			l := checking{list: c.list, check: c.check, runs: &runs}
			cfg := checkingConfig(t, l, root)
			var heard domaineventtest.Memory
			cfg.Events = &heard

			left, problem := checkingPassOne(formPassOneBy, l, cfg, root)

			paths := plannedPaths(t, &heard)
			if !strings.Contains(problem, c.want) || len(left) != 0 || len(runs) != c.runs || paths != "listing" {
				t.Errorf("problem %q, survivors %v, %d runs of the helper, paths %q; want a problem with %q, none, %d and listing", problem, left, len(runs), paths, c.want, c.runs)
			}
		})
	}
}
