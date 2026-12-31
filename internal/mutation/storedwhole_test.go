package mutation

import (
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
)

// An undo of a test edit takes the stored report of the whole run (#2135,
// Q74): it is of the same files and functions, and it has each mutant that a
// partial run would run. No helper starts. A redo of the edit takes the stored
// report of the partial run.
func TestAnUndoOfATestEditTakesTheReportOfTheWholeRun(t *testing.T) {
	whole := sparePass{caught: map[int]string{3: "test_add"}} // no test catches lines 2 and 6
	edited := sparePass{
		caught: map[int]string{2: "test_new", 3: "test_add", 6: "test_new"},
		tests:  spareTests + spareNew,
		ran:    map[string][]int{"test_new": {2, 3, 6}},
	}

	runs, survivors, _ := spareRuns(t, whole, edited, whole, edited)

	if want := []string{"2:test_new 6:test_new"}; !slices.Equal(runs[1], want) || len(survivors[1]) != 0 {
		t.Errorf("the edit: runs %q, survivors on lines %v; want %q, none", runs[1], survivors[1], want)
	}
	if len(runs[2]) != 0 || !slices.Equal(survivors[2], []int{2, 6}) {
		t.Errorf("the undo: runs %q, survivors on lines %v; want none, [2 6]", runs[2], survivors[2])
	}
	if len(runs[3]) != 0 || len(survivors[3]) != 0 {
		t.Errorf("the redo: runs %q, survivors on lines %v; want none, none", runs[3], survivors[3])
	}
}

// A mutant that no test caught keeps its answer when another mutant of its
// function runs again (#2135): it is still a survivor.
func TestAKeptMutantThatNoTestCaughtIsASurvivorOfAPartialRun(t *testing.T) {
	open := map[int]string{3: "test_add", 6: "test_sub"} // no test catches line 2
	addGone := ". ./calc.toy\n" + spareMore + spareSub

	runs, survivors, _ := spareRuns(t, sparePass{caught: open}, sparePass{caught: open, tests: addGone, ran: map[string][]int{"test_add": {}}})

	if want := []string{"3:test_more"}; !slices.Equal(runs[1], want) || !slices.Equal(survivors[1], []int{2, 3}) {
		t.Errorf("runs %q, survivors on lines %v; want %q, [2 3]", runs[1], survivors[1], want)
	}
}

// helping is filed with a pass-one helper, which a run without c.PassOne does
// not use.
type helping struct{ filed }

func (helping) PassOneFor(lang.PassOneRun) lang.Language { return nil }

func (helping) PassOneStats([]byte) lang.PassOneStats { return lang.PassOneStats{} }

func (helping) PassOneFingerprint() string { return "" }

func (helping) Parts(_ []byte, n int) ([]map[string]string, error) {
	return make([]map[string]string, n), nil
}

func (helping) Part(argv []string) []string { return argv }

// With the pass-one helper off, the function runs whole (#2135): the verdict
// of the run counts for a mutant with a kept answer too.
func TestWithTheHelperOffTheFunctionRunsWhole(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // the user's cache on macOS
	root := fixture.Committed(t, map[string]string{"calc.toy": spareCalc, "calc_test.toy": spareTests})
	dir := t.TempDir()
	k := helping{filed{log: filepath.Join(dir, "log"), report: filepath.Join(dir, "report")}}
	c := runner.LoadConfig()
	c.TestTimeout, c.PassOne, c.Cache = 10*time.Second, false, t.TempDir()
	var got [][]int
	for _, p := range []struct{ report, tests string }{
		{"survived calc.toy 2 x\nkilled calc.toy 3 x\ncaught calc.toy 3 test_add\n", spareTests},
		{"survived calc.toy 2 x\nsurvived calc.toy 3 x\n", spareTests + spareNew},
	} {
		fixture.WriteFile(t, k.report, p.report)
		c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
		left, problem := PassOneMappedBy(runwire.Broker, git.Adapter{}, map[string]cycle.Target{".": {Funcs: []string{"add"}}}, k, plainSelection(k, c, root), c, root, map[string]string{"calc_test.toy": p.tests}, func(lang.Mutant) bool {
			return true
		})
		if problem != "" {
			t.Fatal(problem)
		}
		lines := []int{}
		for _, m := range left {
			lines = append(lines, m.Line)
		}
		slices.Sort(lines)
		got = append(got, lines)
	}
	if !slices.Equal(got[0], []int{2}) || !slices.Equal(got[1], []int{2, 3}) {
		t.Errorf("survivors on lines %v; want [2] and [2 3]", got)
	}
}

// A partial run can take a whole report, of the wrapper or of the store. The
// answer of a kept mutant stays as it was (#2135): here line 2 keeps the name
// of its test, though the whole report has none for it.
func TestAWholeReportChangesNoKeptAnswer(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": spareCalc, "calc_test.toy": spareTests})
	l := typeChecked{}
	c := runner.LoadConfig()
	c.Cache, c.Metrics = t.TempDir(), filepath.Join(t.TempDir(), "metrics")
	pass := func(report string, ids map[string]string) {
		run := func(_ func([]byte), parse func([]byte) ([]lang.Mutant, error), _ []string) (map[lang.Mutant]bool, string) {
			_, _ = parse([]byte(report)) // it has no survivor
			return nil, ""
		}
		r := mappedRun{
			argv:      func(f string) []string { return []string{"run", f} },
			tests:     func([]string) (map[string]string, bool) { return ids, true },
			survivors: l.ParseSurvivors,
			set:       run,
			partial: func(_ spared, known func([]byte), parse func([]byte) ([]lang.Mutant, error), funcs []string) (map[lang.Mutant]bool, string) {
				return run(known, parse, funcs)
			},
		}
		oc := (&runner.OutcomeCache{Lang: l, Root: root}).Start(git.Adapter{}, c)
		if _, problem := mappedPackageOf(l, c, oc, root, ".", []string{"add"}, "", map[string]string{}, map[string]string{}, func(lang.Mutant) bool { return true }, r); problem != "" {
			t.Fatal(problem)
		}
	}
	killed := "killed calc.toy 2 \tx=$1\nkilled calc.toy 3 \techo $((x + $2))\ncaught calc.toy 3 test_add\n"

	pass(killed+"caught calc.toy 2 test_more\n", map[string]string{"test_add": "1", "test_more": "1"})
	pass(killed, map[string]string{"test_add": "2", "test_more": "1"}) // line 3 runs again
	pass(killed, map[string]string{"test_add": "2", "test_more": "1"})

	if got, want := mapLines(t, c.Metrics), []mapLine{{".", 0, 0, 0}, {".", 1, 1, 0}, {".", 2, 0, 0}}; !slices.Equal(got, want) {
		t.Errorf("detection map lines %v, want %v", got, want)
	}
}
