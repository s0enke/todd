package golang

import (
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// The plan keeps a mutant's tests that reach it through a child process apart
// (#1740): the helper runs them in its copy of the tree, by patterns of their
// own, and the others as before.
func TestPassOneForByChild(t *testing.T) {
	run := lang.PassOneRun{Mutants: []lang.PassOneMutant{
		{Mutant: lang.Mutant{ID: "both"}, Tests: []string{"TestA", "TestB/x", "TestC"}, ByChild: []string{"TestB/x", "TestC"}},
		{Mutant: lang.Mutant{ID: "child"}, Tests: []string{"TestC"}, ByChild: []string{"TestC"}},
		{Mutant: lang.Mutant{ID: "own"}, Tests: []string{"TestA"}},
	}, Limit: time.Second}

	fm := Go{}.PassOneFor(run).(filesMutator).MutationFiles("calc", nil)

	var plan []struct {
		Runs      []string `json:"runs"`
		ChildRuns []string `json:"child_runs"`
	}
	if err := json.Unmarshal(fm[".todd-passone/plan.json"], &plan); err != nil || len(plan) != 3 {
		t.Fatalf("plan %+v, %v; want three entries", plan, err)
	}
	for i, want := range []struct{ runs, child []string }{
		{[]string{"^(TestA)$"}, []string{"^(TestB)$/^(x)$", "^(TestC)$"}},
		{nil, []string{"^(TestC)$"}},
		{[]string{"^(TestA)$"}, nil},
	} {
		if !slices.Equal(plan[i].Runs, want.runs) || !slices.Equal(plan[i].ChildRuns, want.child) {
			t.Errorf("mutant %d: runs %q, child %q; want %q, %q", i+1, plan[i].Runs, plan[i].ChildRuns, want.runs, want.child)
		}
	}
}
