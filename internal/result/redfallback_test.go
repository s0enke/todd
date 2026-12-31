package result

import (
	"os"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
)

// A red tree's coverage run of its affected tests is not the last word
// (#990): one that fails, as when a test elsewhere no longer builds, gives
// way to the plain run of those tests (#221), and a unit it says failed
// runs again plainly, which tells a panic (amber) from a failure.
func TestRedEditCoverageRunFallsBack(t *testing.T) {
	for _, c := range []struct {
		name, cov, units string
		result           lang.Result
		cause            string
	}{
		{"a test elsewhere does not build", toyBroken, "build-failed geo.toy\n", lang.Amber, "compile-error"},
		{"a unit panics", "ran calc.toy 1\npanic test_add\n", "panic test_add\n", lang.Amber, "panic"},
	} {
		t.Run(c.name, func(t *testing.T) {
			root, log := toyProject(t)
			if s, problem := BeforeOf(runwire.Kept, git.Adapter{}, toyCanned{dirty: toyNone, all: toyGreen, cov: toyCovMap, log: log}, config(), root, nil); problem != "" || s.Result != lang.Green {
				t.Fatalf("before: %v %q", s.Result, problem)
			}
			if err := os.Remove(log); err != nil {
				t.Fatal(err)
			}

			s, problem := State(runwire.Kept, git.Adapter{}, toyCanned{dirty: toyNone, all: toyGreen, units: c.units, cov: c.cov, log: log}, config(), root, map[string]string{"calc.toy": toySub}, true)

			want := []string{"dirty", "map", "units"}
			if got := testRuns(t, log); problem != "" || s.Result != c.result || s.Cause != c.cause || !slices.Equal(got, want) {
				t.Errorf("got %v %q %q, runs %v; want %v %q, runs %v", s.Result, s.Cause, problem, got, c.result, c.cause, want)
			}
		})
	}
}
