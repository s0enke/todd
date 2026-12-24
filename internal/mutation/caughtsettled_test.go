package mutation

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// CaughtCounted is Caught with how many mutants pass one settled (#1350):
// the report's killed and survived ones. m3's units span two packages: it
// joins the run of each (#1739), and no report names it, so it is not
// settled.
func TestCaughtSettled(t *testing.T) {
	root := caughtInRoot(t)
	weak, add := []lang.Unit{{Package: ".", Test: "test_weak"}}, []lang.Unit{{Package: ".", Test: "test_add"}}
	units := map[string][]lang.Unit{"m1": weak, "m2": add, "m3": {{Package: ".", Test: "test_add"}, {Package: "other", Test: "test_add"}}, "m4": add}
	of := func(m lang.Mutant) []lang.Unit { return units[m.ID] }
	mutants := []lang.Mutant{caughtInMutant("m1"), caughtInMutant("m2"), caughtInMutant("m3"), caughtInMutant("m4")}
	c := runner.LoadConfig()
	c.PassOne = true

	got, settled, _, problem := CaughtCounted(git.Adapter{}, newCaughtPassOne("printf 'k m1\\ns m2\\nk m4\\n' > report"), c, map[string]string{".": ".", "other": "other"}, root, nil, mutants, withCPU(of))

	if problem != "" || settled != 3 || !slices.Equal(got, []bool{true, false, true, true}) {
		t.Errorf("caught %v, settled %d, problem %q; want [true false true true], 3 settled", got, settled, problem)
	}
}

// No mutants: none settled, and no run.
func TestCaughtSettledNone(t *testing.T) {
	c := runner.LoadConfig()
	c.PassOne = true

	_, settled, _, problem := CaughtCounted(git.Adapter{}, newCaughtPassOne("false"), c, map[string]string{".": "."}, t.TempDir(), nil, nil, nil)

	if problem != "" || settled != 0 {
		t.Errorf("settled %d, problem %q; want none", settled, problem)
	}
}
