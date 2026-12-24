package golang

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang/passoneplan"
)

// A mutant planned at its own wall limit, but without a CPU limit of its own,
// takes the run's (#1791): no mutant runs without one, as the port says.
func TestPassOneForOwnLimitTakesTheRunsCPULimit(t *testing.T) {
	m := lang.Mutant{File: "calc/calc.go", Line: 3, Mutator: "arithmetic/base", Diff: "d1", ID: "m1"}
	run := lang.PassOneRun{Mutants: []lang.PassOneMutant{{Mutant: m, Tests: []string{"TestA"}, Limit: 12 * time.Second}}, Limit: 5 * time.Second, CPULimit: 14 * time.Second}

	fm := Go{}.PassOneFor(run).(filesMutator).MutationFiles("calc", nil)

	var plan []passoneplan.PlanEntry
	if err := json.Unmarshal(fm[".todd-passone/plan.json"], &plan); err != nil {
		t.Fatal(err)
	}
	if len(plan) != 1 || plan[0].LimitMs != 12000 || plan[0].CPULimitMs != 14000 {
		t.Errorf("plan %+v; want its own wall limit, 12000 ms, and the run's CPU limit, 14000 ms", plan)
	}
}
