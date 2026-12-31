package refactor

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// After a test edit, a mutant the tests miss on a line the changed tests
// ran is judged on the tree before the edit alone, with the package's
// tests (Q89, #960): no mutation run of the functions holding it, whose
// other mutants the verdict never reads. A mutant they caught before is
// lost; one they missed before too is not.
func TestOfJudgesMissedMutantsBeforeTheEditAlone(t *testing.T) {
	for _, tc := range []struct {
		name  string
		catch string // a test fails before the edit once calc.toy lacks it
		cause string
	}{
		{"caught before", toyAddLine, "test-weakened"},
		{"missed before", "", "refactor"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_TEST_TIMEOUT", "60s")
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})
			k := toyScripted{named: toyGreen, profile: toyAddRan, after: toyReport("survived", toyAdd),
				before: toyReport("killed", toyAdd), catch: tc.catch, log: filepath.Join(t.TempDir(), "runs")}

			v := OfGated(runwire.Broker, runwire.Kept, git.Adapter{}, k, runner.LoadConfig(), root, "calc_test.toy", toyReworded, judge.State{Result: lang.Green}, nil)

			got := runs(t, k.log)
			before := slices.ContainsFunc(got, func(r string) bool { return strings.Contains(r, "mutation-before") })
			if v.Cause != tc.cause || before {
				t.Errorf("verdict %+v, runs %v; want %s and no mutation run before the edit", v, got, tc.cause)
			}
		})
	}
}
