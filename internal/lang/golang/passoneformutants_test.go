package golang

import (
	"bytes"
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang/passoneplan"
)

// A run that carries its mutants with their own tests (#1148) plans each
// mutant with the -run patterns todd's units run of those tests takes: one per
// test with data sets, the top-level tests in one. The helper runs them apart,
// so TestA/y cannot kill a mutant planned against TestA/x and TestB/y.
func TestPassOneForMutantsRuns(t *testing.T) {
	m := lang.Mutant{File: "calc/calc.go", Line: 3, Mutator: "arithmetic/base", Diff: "d1", ID: "m1"}
	run := lang.PassOneRun{Mutants: []lang.PassOneMutant{{Mutant: m, Tests: []string{"TestB/y", "TestA/x", "TestC"}}}, Limit: time.Second}

	fm := Go{}.PassOneFor(run).(filesMutator).MutationFiles("calc", nil)

	var plan []passoneplan.PlanEntry
	if err := json.Unmarshal(fm[".todd-passone/plan.json"], &plan); err != nil {
		t.Fatal(err)
	}
	want := []string{"^(TestA)$/^(x)$", "^(TestB)$/^(y)$", "^(TestC)$"}
	if len(plan) != 1 || !slices.Equal(plan[0].Runs, want) {
		t.Errorf("plan %+v; want one entry with runs %q", plan, want)
	}
}

// A run that carries its mutants with their own tests (#1148) plans each
// mutant against its own tests at the run's limit, and lists an entry for each
// that reads back as that mutant, in the same order.
func TestPassOneForMutants(t *testing.T) {
	m1 := lang.Mutant{File: "calc/calc.go", Line: 3, Mutator: "arithmetic/base", Diff: "d1", ID: "m1"}
	m2 := lang.Mutant{File: "calc/calc.go", Line: 5, Mutator: "numbers/incrementer", Diff: "d2", ID: "m2"}
	run := lang.PassOneRun{Mutants: []lang.PassOneMutant{{Mutant: m1, Tests: []string{"TestA"}}, {Mutant: m2, Tests: []string{"TestB"}}}, Limit: 5 * time.Second, Checked: true}

	fm := Go{}.PassOneFor(run).(filesMutator).MutationFiles("calc", nil)

	planned := passoneplan.Plan([]lang.Mutant{m1, m2}, [][]string{{"TestA"}, {"TestB"}}, 5*time.Second)
	planned[0].Runs, planned[1].Runs = []string{"^(TestA)$"}, []string{"^(TestB)$"}
	wantPlan, _ := json.Marshal(planned)
	if !bytes.Equal(fm[".todd-passone/plan.json"], wantPlan) {
		t.Errorf("plan.json = %s; want %s", fm[".todd-passone/plan.json"], wantPlan)
	}
	var listed []entry
	if err := json.Unmarshal(fm[".todd-passone/listing.json"], &listed); err != nil {
		t.Fatal(err)
	}
	if got := mutants(listed); !slices.Equal(got, []lang.Mutant{m1, m2}) {
		t.Errorf("listing.json reads as %v; want %v", got, []lang.Mutant{m1, m2})
	}
}
