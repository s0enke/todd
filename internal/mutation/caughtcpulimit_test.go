package mutation

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// A caught pass-one run carries the CPU limit of its mutants' units, each
// counted once, from their CPU times in the map (#1439). A unit without one
// leaves the run without a CPU limit: then no helper runs, and each mutant
// goes to its own run (#1791).
func TestCaughtPassOneCPULimit(t *testing.T) {
	root := caughtInRoot(t)
	add := lang.Unit{Package: ".", Test: "test_add", CPU: 3 * time.Second}
	weak := lang.Unit{Package: ".", Test: "test_weak", CPU: 5 * time.Second}
	c := runner.LoadConfig()
	c.PassOne = true

	for _, tc := range []struct {
		name   string
		units  map[string][]lang.Unit
		limits []time.Duration // of the helper runs
	}{
		{"timed", map[string][]lang.Unit{"m1": {add}, "m2": {add, weak}}, []time.Duration{runner.CPULimit([]lang.Unit{add, weak})}},
		{"untimed", map[string][]lang.Unit{"m1": {add}, "m2": {{Package: ".", Test: "test_weak"}}}, nil},
	} {
		l := newCaughtPassOne("printf 'k m1\\ns m2\\n' > report")
		of := func(m lang.Mutant) []lang.Unit { return tc.units[m.ID] }

		got, problem := Caught(git.Adapter{}, l, c, map[string]string{".": "."}, root, nil, []lang.Mutant{caughtInMutant("m1"), caughtInMutant("m2")}, of)

		var limits []time.Duration
		for _, r := range *l.runs {
			limits = append(limits, r.CPULimit)
		}
		if !slices.Equal(limits, tc.limits) || len(got) != 2 || problem != "" {
			t.Errorf("%s: caught %v, problem %q, CPU limits of the helper runs %v; want an answer for each mutant, limits %v", tc.name, got, problem, limits, tc.limits)
		}
	}
}
