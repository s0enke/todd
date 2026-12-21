package mutation

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// A caught pass-one run carries the CPU limit of its mutants' units, each
// counted once, from their CPU times in the map (#1439); a unit without one
// leaves the run without a CPU limit.
func TestCaughtPassOneCPULimit(t *testing.T) {
	root := caughtInRoot(t)
	add := lang.Unit{Package: ".", Test: "test_add", CPU: 3 * time.Second}
	weak := lang.Unit{Package: ".", Test: "test_weak", CPU: 5 * time.Second}
	c := runner.LoadConfig()
	c.PassOne = true

	for _, tc := range []struct {
		name  string
		units map[string][]lang.Unit
		want  time.Duration
	}{
		{"timed", map[string][]lang.Unit{"m1": {add}, "m2": {add, weak}}, runner.CPULimit([]lang.Unit{add, weak})},
		{"untimed", map[string][]lang.Unit{"m1": {add}, "m2": {{Package: ".", Test: "test_weak"}}}, 0},
	} {
		l := newCaughtPassOne("printf 'k m1\\ns m2\\n' > report")
		of := func(m lang.Mutant) []lang.Unit { return tc.units[m.ID] }

		Caught(toddignore.VCS, l, c, map[string]string{".": "."}, root, nil, []lang.Mutant{caughtInMutant("m1"), caughtInMutant("m2")}, of)

		if len(*l.runs) != 1 || (*l.runs)[0].CPULimit != tc.want {
			t.Errorf("%s: runs %+v; want one at CPU limit %s", tc.name, *l.runs, tc.want)
		}
	}
}
