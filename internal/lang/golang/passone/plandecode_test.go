package main

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang/passoneplan"
)

// The plan todd's adapter writes decodes into the helper's mutant with every
// field intact (#1118 prefactor): passoneplan.Plan builds the adapter's plan
// and the helper reads it back as []mutant, so their JSON tags must line up —
// n, mutant, tests, limit_ms — including a mutant with no tests (all the
// package's tests).
func TestPlanDecodesIntoMutant(t *testing.T) {
	mutants := []lang.Mutant{{ID: "a"}, {ID: "b"}}
	plan := passoneplan.Plan(mutants, [][]string{{"TestX", "TestY"}, nil}, 7*time.Second)

	b, err := json.Marshal(plan)
	if err != nil {
		t.Fatal(err)
	}
	var got []mutant
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatalf("decode %s: %v", b, err)
	}

	want := []mutant{
		{N: 1, ID: "a", Tests: []string{"TestX", "TestY"}, LimitMs: 7000},
		{N: 2, ID: "b", LimitMs: 7000},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("decoded %+v, want %+v", got, want)
	}
}
