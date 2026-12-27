package mutation

import (
	"maps"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// spanPassOne is caughtPassOne whose helper run writes the report of its
// package's script, and records each package's run mutants (#1739). A
// report line "r <id>" names a mutant its type check removed.
type spanPassOne struct {
	caughtPassOne
	scripts map[string]string
	ran     map[string][]lang.PassOneMutant
}

func newSpanPassOne(scripts map[string]string) spanPassOne {
	return spanPassOne{caughtPassOne: newCaughtPassOne(""), scripts: scripts, ran: map[string][]lang.PassOneMutant{}}
}

func (p spanPassOne) PassOneFor(run lang.PassOneRun) lang.Language {
	return spanPassOneRun{p, run}
}

func (spanPassOne) PassOneStats(b []byte) lang.PassOneStats {
	var s lang.PassOneStats
	for _, m := range statusIDs(b, "r") {
		s.TypeCheckRemovedMutants = append(s.TypeCheckRemovedMutants, lang.PassOneRemoved{ID: m.ID})
	}
	return s
}

// spanPassOneRun is spanPassOne's helper run of one PassOneRun.
type spanPassOneRun struct {
	spanPassOne
	run lang.PassOneRun
}

func (r spanPassOneRun) Mutation(pkg string, _ []string) ([]string, string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.ran[pkg] = r.run.Mutants
	return []string{"sh", "-c", r.scripts[pkg]}, "report"
}

// A mutant whose tests span test packages joins the pass-one run of each of
// them, with its tests of that package (#1739). One report that names it
// killed, or removed by its type check, catches it: its tests there are weak,
// so its own run would let it survive. Every report naming it survived leaves
// it not caught, with no run of its own: that run would catch it through
// test_add. A report that does not name it, or a run that fails, leaves it to
// its own run. Each case has its mirror, so the order of the runs decides
// none.
func TestCaughtInPassOneSpansTestPackages(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      caughtInSrc,
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_weak() {\n\tadd 2 3\n}\ntest_weak2() {\n\tadd 2 3\n}\n",
	})
	c := runner.LoadConfig()
	c.PassOne = true
	killed, removed, survived, unnamed, failed := "printf 'k m1\\n' > report", "printf 'r m1\\n' > report", "printf 's m1\\n' > report", ": > report", "exit 3"
	weak, strong := [2]string{"test_weak", "test_weak2"}, [2]string{"test_add", "test_weak"}
	for _, tc := range []struct {
		name    string
		tests   [2]string // the mutant's test of . and of other
		scripts [2]string // the report of . and of other
		want    bool
	}{
		{". killed", weak, [2]string{killed, survived}, true},
		{"other killed", weak, [2]string{survived, killed}, true},
		{". removed", weak, [2]string{removed, survived}, true},
		{"other removed", weak, [2]string{survived, removed}, true},
		{"all survived", strong, [2]string{survived, survived}, false},
		{". unnamed", strong, [2]string{unnamed, survived}, true},
		{"other unnamed", strong, [2]string{survived, unnamed}, true},
		{". failed", strong, [2]string{failed, survived}, true},
		{"other failed", strong, [2]string{survived, failed}, true},
	} {
		l := newSpanPassOne(map[string]string{".": tc.scripts[0], "other": tc.scripts[1]})
		m := caughtInMutant("m1")
		want := map[string][]string{".": {tc.tests[0]}, "other": {tc.tests[1]}}

		got, problem := caughtWithCPU(git.Adapter{}, l, c, map[string]string{".": ".", "other": "other"}, root, nil, []lang.Mutant{m}, func(lang.Mutant) []lang.Unit {
			return []lang.Unit{{Package: ".", Test: tc.tests[0]}, {Package: "other", Test: tc.tests[1]}}
		})

		if problem != "" || !slices.Equal(got, []bool{tc.want}) {
			t.Errorf("%s: caught %v, problem %q; want [%v]", tc.name, got, problem, tc.want)
		}
		settled := tc.scripts[0] == killed || tc.scripts[0] == removed // the run of . settles m1: other's run is not needed (#238)
		if pkgs := slices.Sorted(maps.Keys(l.ran)); !settled && !slices.Equal(pkgs, []string{".", "other"}) {
			t.Errorf("%s: pass-one runs of %v; want one of . and one of other", tc.name, pkgs)
		}
		for pkg, ms := range l.ran {
			if len(ms) != 1 || ms[0].Mutant != m || !slices.Equal(ms[0].Tests, want[pkg]) {
				t.Errorf("%s: run of %s took %+v; want m1 with its test of that package, %v", tc.name, pkg, ms, want[pkg])
			}
		}
	}
}
