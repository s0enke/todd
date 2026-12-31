package golang

import (
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// The plan names no test of a mutant "by child" (#2019): the helper runs all
// of the mutant's tests in one way, those that start a child process too.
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
	for i, want := range [][]string{
		{"^(TestA|TestC)$", "^(TestB)$/^(x)$"},
		{"^(TestC)$"},
		{"^(TestA)$"},
	} {
		if !slices.Equal(plan[i].Runs, want) || len(plan[i].ChildRuns) != 0 {
			t.Errorf("mutant %d: runs %q, child %q; want %q, none", i+1, plan[i].Runs, plan[i].ChildRuns, want)
		}
	}
}
