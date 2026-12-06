package mutation

import (
	"reflect"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// Plan numbers each mutant from 1 in listing order, carries its id and the
// tests to run it against (nil: all the package's tests), and gives every
// mutant Q84's limit for the unmutated tests' time t0, in whole
// milliseconds, never 0 (#1090). The tests per mutant are the only input
// #1094 changes.
func TestPlan(t *testing.T) {
	mutants := []lang.Mutant{{ID: "a"}, {ID: "b"}, {ID: "c"}}

	// slice 1: nil tests is all the package's tests; t0 = 3 s -> 16 s.
	all := Plan(mutants, nil, 3*time.Second)
	want := []PlanEntry{
		{N: 1, ID: "a", LimitMs: 16000},
		{N: 2, ID: "b", LimitMs: 16000},
		{N: 3, ID: "c", LimitMs: 16000},
	}
	if !reflect.DeepEqual(all, want) {
		t.Errorf("all tests: got %+v, want %+v", all, want)
	}

	// a zero test time still bounds the run: 10 s, never 0.
	if z := Plan(mutants[:1], nil, 0); z[0].LimitMs != 10000 {
		t.Errorf("t0 0: limit_ms %d, want 10000 (never 0)", z[0].LimitMs)
	}

	// the tests per mutant are carried through; t0 = 1 s -> 12 s.
	per := Plan(mutants, [][]string{{"TestX"}, nil, {"TestY", "TestZ"}}, time.Second)
	want2 := []PlanEntry{
		{N: 1, ID: "a", Tests: []string{"TestX"}, LimitMs: 12000},
		{N: 2, ID: "b", LimitMs: 12000},
		{N: 3, ID: "c", Tests: []string{"TestY", "TestZ"}, LimitMs: 12000},
	}
	if !reflect.DeepEqual(per, want2) {
		t.Errorf("tests per mutant: got %+v, want %+v", per, want2)
	}
}
