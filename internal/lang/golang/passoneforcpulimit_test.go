package golang

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang/passoneplan"
)

// A mutant that carries its own CPU limit (#1439) is planned at it; one
// without is planned at the run's, and with neither at none, so the helper
// measures one.
func TestPassOneForCPULimit(t *testing.T) {
	m1 := lang.Mutant{File: "calc/calc.go", Line: 3, Mutator: "arithmetic/base", Diff: "d1", ID: "m1"}
	m2 := lang.Mutant{File: "calc/calc.go", Line: 5, Mutator: "numbers/incrementer", Diff: "d2", ID: "m2"}
	for name, c := range map[string]struct {
		run  time.Duration
		want [2]int64
	}{
		"the run's": {14 * time.Second, [2]int64{16000, 14000}},
		"none":      {0, [2]int64{16000, 0}},
	} {
		t.Run(name, func(t *testing.T) {
			run := lang.PassOneRun{Mutants: []lang.PassOneMutant{{Mutant: m1, Tests: []string{"TestA"}, CPULimit: 16 * time.Second}, {Mutant: m2, Tests: []string{"TestB"}}}, Limit: 5 * time.Second, CPULimit: c.run}

			fm := Go{}.PassOneFor(run).(filesMutator).MutationFiles("calc", nil)

			var plan []passoneplan.PlanEntry
			if err := json.Unmarshal(fm[".todd-passone/plan.json"], &plan); err != nil {
				t.Fatal(err)
			}
			if len(plan) != 2 || plan[0].CPULimitMs != c.want[0] || plan[1].CPULimitMs != c.want[1] {
				t.Errorf("plan %+v; want CPU limits %v ms", plan, c.want)
			}
		})
	}
}
