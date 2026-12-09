package golang

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang/passoneplan"
)

// A mutant that carries its own limit is planned at it (#1094); one without
// is planned at the run's limit.
func TestPassOneForMutantsLimit(t *testing.T) {
	m1 := lang.Mutant{File: "calc/calc.go", Line: 3, Mutator: "arithmetic/base", Diff: "d1", ID: "m1"}
	m2 := lang.Mutant{File: "calc/calc.go", Line: 5, Mutator: "numbers/incrementer", Diff: "d2", ID: "m2"}
	run := lang.PassOneRun{Mutants: []lang.PassOneMutant{{Mutant: m1, Tests: []string{"TestA"}, Limit: 12 * time.Second}, {Mutant: m2, Tests: []string{"TestB"}}}, Limit: 5 * time.Second}

	fm := Go{}.PassOneFor(run).(filesMutator).MutationFiles("calc", nil)

	var plan []passoneplan.PlanEntry
	if err := json.Unmarshal(fm[".todd-passone/plan.json"], &plan); err != nil {
		t.Fatal(err)
	}
	if len(plan) != 2 || plan[0].LimitMs != 12000 || plan[1].LimitMs != 5000 {
		t.Errorf("plan %+v; want m1 at 12000 ms, m2 at the run's 5000 ms", plan)
	}
}
