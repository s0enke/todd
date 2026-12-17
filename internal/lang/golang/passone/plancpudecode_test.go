package main

import (
	"encoding/json"
	"testing"

	"github.com/s0enke/todd/internal/lang/golang/passoneplan"
)

// A plan entry's CPU limit, set by todd from its tests' CPU times in the map
// (#1439), reaches the helper's mutant.
func TestPlanCPULimitDecodesIntoMutant(t *testing.T) {
	b, err := json.Marshal([]passoneplan.PlanEntry{{N: 1, ID: "a", LimitMs: 7000, CPULimitMs: 16000}})
	if err != nil {
		t.Fatal(err)
	}
	var got []mutant
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatalf("decode %s: %v", b, err)
	}
	if got[0].CPULimitMs != 16000 {
		t.Errorf("decoded CPU limit %d ms, want 16000", got[0].CPULimitMs)
	}
}
