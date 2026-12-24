package mutation

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// A mutant with two tests in one test package joins that package's pass-one
// run once, with both tests (#1739). Its third test, of another package,
// goes to that package's run alone.
func TestCaughtInPassOneJoinsPackageOnce(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      caughtInSrc,
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_weak() {\n\tadd 2 3\n}\ntest_weak2() {\n\tadd 2 3\n}\n",
	})
	c := runner.LoadConfig()
	c.PassOne = true
	survived := "printf 's m1\\n' > report"
	l := newSpanPassOne(map[string]string{".": survived, "other": survived})
	m := caughtInMutant("m1")

	got, problem := caughtWithCPU(git.Adapter{}, l, c, map[string]string{".": ".", "other": "other"}, root, nil, []lang.Mutant{m}, func(lang.Mutant) []lang.Unit {
		return []lang.Unit{{Package: ".", Test: "test_weak"}, {Package: ".", Test: "test_weak2"}, {Package: "other", Test: "test_add"}}
	})

	if problem != "" || !slices.Equal(got, []bool{false}) {
		t.Errorf("caught %v, problem %q; want [false]", got, problem)
	}
	for pkg, tests := range map[string][]string{".": {"test_weak", "test_weak2"}, "other": {"test_add"}} {
		if ms := l.ran[pkg]; len(ms) != 1 || ms[0].Mutant != m || !slices.Equal(ms[0].Tests, tests) {
			t.Errorf("run of %s took %+v; want m1 once, with %v", pkg, ms, tests)
		}
	}
}
