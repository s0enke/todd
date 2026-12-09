package golang

import (
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// A run of the tested package use can carry a mutant of another package
// (#1148): its plan entry names the mutant's own package (calc), which the
// helper type-checks it in; a mutant of use names none.
func TestPassOneForCrossPackage(t *testing.T) {
	m1 := lang.Mutant{File: "calc/calc.go", Line: 3, Mutator: "arithmetic/base", Diff: "d1", ID: "m1"}
	m2 := lang.Mutant{File: "use/use.go", Line: 5, Mutator: "arithmetic/base", Diff: "d2", ID: "m2"}
	run := lang.PassOneRun{Mutants: []lang.PassOneMutant{{Mutant: m1, Tests: []string{"TestA"}}, {Mutant: m2, Tests: []string{"TestA"}}}, Limit: time.Second}

	fm := Go{}.PassOneFor(run).(filesMutator).MutationFiles("use", nil)

	var plan []struct {
		Pkg string `json:"pkg"`
	}
	if err := json.Unmarshal(fm[".todd-passone/plan.json"], &plan); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range plan {
		got = append(got, e.Pkg)
	}
	if want := []string{"calc", ""}; !slices.Equal(got, want) {
		t.Errorf("plan pkgs %q; want %q", got, want)
	}
}
