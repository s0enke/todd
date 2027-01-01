package mutation

import (
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// caughtPassOne is a toy that is also a PassOner (#1148): PassOneFor records
// the run and returns a mutator whose report is script's output, with the
// package it ran recorded too. The report reads "k <id>" for a killed mutant
// and "s <id>" for a survivor.
type caughtPassOne struct {
	toy.Toy
	script string
	mu     *sync.Mutex
	runs   *[]lang.PassOneRun
	pkgs   *[]string
}

func newCaughtPassOne(script string) caughtPassOne {
	return caughtPassOne{script: script, mu: &sync.Mutex{}, runs: &[]lang.PassOneRun{}, pkgs: &[]string{}}
}

func (p caughtPassOne) PassOneFor(run lang.PassOneRun) lang.Language {
	p.mu.Lock()
	defer p.mu.Unlock()
	*p.runs = append(*p.runs, run)
	return caughtPassOneRun{p}
}

func (caughtPassOne) PassOneStats([]byte) lang.PassOneStats { return lang.PassOneStats{} }

func (caughtPassOne) PassOneFingerprint() string { return "fp" }

func (caughtPassOne) ParseMutation(b []byte) ([]lang.Mutant, error) { return statusIDs(b, "k"), nil }

func (caughtPassOne) ParseSurvivors(b []byte) ([]lang.Mutant, error) { return statusIDs(b, "s"), nil }

// statusIDs are the mutants, by id, of report b's lines of status s.
func statusIDs(b []byte, s string) []lang.Mutant {
	var out []lang.Mutant
	for line := range strings.Lines(string(b)) {
		if f := strings.Fields(line); len(f) == 2 && f[0] == s {
			out = append(out, lang.Mutant{ID: f[1]})
		}
	}
	return out
}

// caughtPassOneRun is caughtPassOne's helper run: its script writes the report.
type caughtPassOneRun struct{ caughtPassOne }

func (r caughtPassOneRun) Mutation(pkg string, _ []string) ([]string, string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	*r.pkgs = append(*r.pkgs, pkg)
	return []string{"sh", "-c", r.script}, "report"
}

const caughtInSrc = "add() {\n\techo $(($1 + $2))\n}\n"

// caughtInMutant blanks add's line: test_add catches it, test_weak does not.
func caughtInMutant(id string) lang.Mutant {
	return lang.Mutant{File: "calc.toy", Line: 2, Mutator: "statement/remove", Diff: "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n", ID: id}
}

func caughtInRoot(t *testing.T) string {
	return fixture.Committed(t, map[string]string{
		"calc.toy":      caughtInSrc,
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_weak() {\n\tadd 2 3\n}\n",
	})
}

// Caught sends the mutants whose units are all of one package (packages
// maps a unit's package to its dir) through one pass-one run of that
// package, each against its own tests (#1148). The report decides a mutant it
// names: killed is caught, survived is not, whatever the per-mutant run would
// say. A mutant whose units span two packages joins the run of each, with its
// tests of that package (#1739). A mutant the reports do not name runs alone
// as before. A nil packages map runs every mutant alone.
func TestCaughtInPassOne(t *testing.T) {
	root := caughtInRoot(t)
	weak, add := []lang.Unit{{Package: ".", Test: "test_weak"}}, []lang.Unit{{Package: ".", Test: "test_add"}}
	killed, survived, cross, unnamed := caughtInMutant("m1"), caughtInMutant("m2"), caughtInMutant("m3"), caughtInMutant("m4")
	units := map[string][]lang.Unit{"m1": weak, "m2": add, "m3": {{Package: ".", Test: "test_add"}, {Package: "other", Test: "test_add"}}, "m4": add}
	of := func(m lang.Mutant) []lang.Unit { return units[m.ID] }
	mutants := []lang.Mutant{killed, survived, cross, unnamed}
	c := runner.LoadConfig()
	c.PassOne = true

	for _, tc := range []struct {
		name     string
		packages map[string]string
		want     []bool
		run      map[string][]lang.PassOneMutant // by package
	}{
		{"no map", nil, []bool{false, true, true, true}, nil},
		{"map", map[string]string{".": ".", "other": "other"}, []bool{true, false, true, true}, map[string][]lang.PassOneMutant{
			".":     {{Mutant: killed, Tests: []string{"test_weak"}}, {Mutant: survived, Tests: []string{"test_add"}}, {Mutant: cross, Tests: []string{"test_add"}}, {Mutant: unnamed, Tests: []string{"test_add"}}},
			"other": {{Mutant: cross, Tests: []string{"test_add"}}},
		}},
	} {
		l := newCaughtPassOne("printf 'k m1\\ns m2\\n' > report")

		got, problem := caughtWithCPU(git.Adapter{}, l, c, tc.packages, root, nil, mutants, of)

		if problem != "" || !slices.Equal(got, tc.want) {
			t.Errorf("%s: caught %v, problem %q; want %v", tc.name, got, problem, tc.want)
		}
		if tc.run == nil {
			if len(*l.runs) != 0 {
				t.Errorf("%s: %d pass-one runs; want none", tc.name, len(*l.runs))
			}
			continue
		}
		if pkgs := slices.Sorted(slices.Values(*l.pkgs)); len(*l.runs) != 2 || !slices.Equal(pkgs, []string{".", "other"}) {
			t.Fatalf("%s: runs %v of packages %v; want a run of . and one of other", tc.name, *l.runs, *l.pkgs)
		}
		for j, r := range *l.runs { // a run's Mutation follows its PassOneFor
			want := tc.run[(*l.pkgs)[j]]
			if !slices.EqualFunc(r.Mutants, want, func(a, b lang.PassOneMutant) bool {
				return a.Mutant == b.Mutant && slices.Equal(a.Tests, b.Tests)
			}) || r.Limit == 0 {
				t.Errorf("%s: run of %s %+v; want mutants %v at a limit", tc.name, (*l.pkgs)[j], r, want)
			}
		}
	}
}

// A timing run that is not green, a failing test or one that does not build,
// sends no mutant through pass one (#1205): each runs alone, and its own run
// decides it.
func TestCaughtInPassOneAfterNotGreenTimingRun(t *testing.T) {
	c := runner.LoadConfig()
	c.PassOne = true
	for _, tc := range []struct{ name, test string }{
		{"red", ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 6 ]\n}\n"},
		{"unbuilt", ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n"},
	} {
		root := fixture.Committed(t, map[string]string{"calc.toy": caughtInSrc, "calc_test.toy": tc.test})
		l := newCaughtPassOne("printf 's m1\\n' > report")

		got, problem := caughtWithCPU(git.Adapter{}, l, c, map[string]string{".": "."}, root, nil, []lang.Mutant{caughtInMutant("m1")}, func(lang.Mutant) []lang.Unit {
			return []lang.Unit{{Package: ".", Test: "test_add"}}
		})

		if problem != "" || !slices.Equal(got, []bool{true}) || len(*l.runs) != 0 {
			t.Errorf("%s: caught %v, problem %q, %d runs; want the per-mutant [true], no pass-one run", tc.name, got, problem, len(*l.runs))
		}
	}
}

// With PassOne off, Caught runs every mutant alone, map or not (#1148).
func TestCaughtInPassOneOff(t *testing.T) {
	root := caughtInRoot(t)
	l := newCaughtPassOne("printf 'k m1\\n' > report")
	c := runner.LoadConfig()
	c.PassOne = false

	got, problem := caughtWithCPU(git.Adapter{}, l, c, map[string]string{".": "."}, root, nil, []lang.Mutant{caughtInMutant("m1")}, func(lang.Mutant) []lang.Unit {
		return []lang.Unit{{Package: ".", Test: "test_weak"}}
	})

	if problem != "" || !slices.Equal(got, []bool{false}) || len(*l.runs) != 0 {
		t.Errorf("caught %v, problem %q, %d runs; want the per-mutant [false], no pass-one run", got, problem, len(*l.runs))
	}
}

// A nil map keeps every mutant out of pass one (#1148), one with no units
// too: it runs alone, as Caught has it.
func TestCaughtInNilMapNoUnits(t *testing.T) {
	root := caughtInRoot(t)
	l := newCaughtPassOne("printf 's m1\\n' > report")
	c := runner.LoadConfig()
	c.PassOne = true

	got, problem := caughtWithCPU(git.Adapter{}, l, c, nil, root, nil, []lang.Mutant{caughtInMutant("m1")}, func(lang.Mutant) []lang.Unit { return nil })

	if problem != "" || !slices.Equal(got, []bool{true}) || len(*l.runs) != 0 {
		t.Errorf("caught %v, problem %q, %d runs; want the per-mutant [true], no pass-one run", got, problem, len(*l.runs))
	}
}

// With a map, a mutant with no units stays out of pass one too (#1148): its
// own run decides it, as Caught has it.
func TestCaughtInMapNoUnits(t *testing.T) {
	root := caughtInRoot(t)
	l := newCaughtPassOne("printf 's m1\\n' > report")
	c := runner.LoadConfig()
	c.PassOne = true

	got, problem := caughtWithCPU(git.Adapter{}, l, c, map[string]string{".": "."}, root, nil, []lang.Mutant{caughtInMutant("m1")}, func(lang.Mutant) []lang.Unit { return nil })

	if problem != "" || !slices.Equal(got, []bool{true}) || len(*l.runs) != 0 {
		t.Errorf("caught %v, problem %q, %d runs; want the per-mutant [true], no pass-one run", got, problem, len(*l.runs))
	}
}

// Each pass-one run of Caught emits one event (#1148): its package, how many
// mutants it took, how many the report named killed and survived, how many fell
// back to their own run, and the run's problem, so a measurement shows pass one
// fired.
func TestCaughtInLogsPassOne(t *testing.T) {
	root := caughtInRoot(t)
	units := map[string][]lang.Unit{"m1": {{Package: ".", Test: "test_weak"}}, "m2": {{Package: ".", Test: "test_add"}}, "m4": {{Package: ".", Test: "test_add"}}}
	mutants := []lang.Mutant{caughtInMutant("m1"), caughtInMutant("m2"), caughtInMutant("m4")}
	for _, tc := range []struct {
		script                     string
		killed, survived, fallback int
		problem                    bool
	}{
		{"printf 'k m1\\ns m2\\n' > report", 1, 1, 1, false},
		{"exit 3", 0, 0, 3, true},
	} {
		c := runner.LoadConfig()
		c.PassOne = true
		var heard domaineventtest.Memory
		c.Events = &heard

		_, _ = caughtWithCPU(git.Adapter{}, newCaughtPassOne(tc.script), c, map[string]string{".": "."}, root, nil, mutants, func(m lang.Mutant) []lang.Unit { return units[m.ID] })

		events := eventsOf[domainevent.PassOneCaught](&heard)
		if len(events) != 1 {
			t.Fatalf("%s: %d PassOneCaught events; want 1", tc.script, len(events))
		}
		e := events[0]
		if e.Package != "." || e.Mutants != 3 || e.Killed != tc.killed || e.Survived != tc.survived || e.Fallback != tc.fallback || (e.Problem != "") != tc.problem {
			t.Errorf("%s: event %+v; want package ., 3 mutants, %v killed, %v survived, %v fallback, problem %v", tc.script, e, tc.killed, tc.survived, tc.fallback, tc.problem)
		}
	}
}

// A pass-one run that fails leaves its package's mutants to their own runs
// (#1148): the per-mutant verdicts, no problem.
func TestCaughtInPassOneProblemFallsBack(t *testing.T) {
	root := caughtInRoot(t)
	units := map[string][]lang.Unit{"m1": {{Package: ".", Test: "test_weak"}}, "m2": {{Package: ".", Test: "test_add"}}}
	c := runner.LoadConfig()
	c.PassOne = true
	l := newCaughtPassOne("exit 3")

	got, problem := caughtWithCPU(git.Adapter{}, l, c, map[string]string{".": "."}, root, nil, []lang.Mutant{caughtInMutant("m1"), caughtInMutant("m2")}, func(m lang.Mutant) []lang.Unit { return units[m.ID] })

	if problem != "" || !slices.Equal(got, []bool{false, true}) || len(*l.runs) != 1 {
		t.Errorf("caught %v, problem %q, %d runs; want the per-mutant [false true] after one failed run", got, problem, len(*l.runs))
	}
}
