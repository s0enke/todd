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
// mutant against its own tests at the run's limit, and lists an entry for each
// that reads back as that mutant, in the same order.
func TestPassOneForMutants(t *testing.T) {
	m1 := lang.Mutant{File: "calc/calc.go", Line: 3, Mutator: "arithmetic/base", Diff: "d1", ID: "m1"}
	m2 := lang.Mutant{File: "calc/calc.go", Line: 5, Mutator: "numbers/incrementer", Diff: "d2", ID: "m2"}
	run := lang.PassOneRun{Mutants: []lang.PassOneMutant{{Mutant: m1, Tests: []string{"TestA"}}, {Mutant: m2, Tests: []string{"TestB"}}}, Limit: 5 * time.Second, Checked: true}

	fm := Go{}.PassOneFor(run).(filesMutator).MutationFiles("calc", nil)

	wantPlan, _ := json.Marshal(passoneplan.Plan([]lang.Mutant{m1, m2}, [][]string{{"TestA"}, {"TestB"}}, 5*time.Second))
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
