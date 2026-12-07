package mutation

import (
	"reflect"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang/passoneplan"
)

// Plan numbers each mutant from 1 in listing order, carries its id and the
// tests to run it against (nil: all the package's tests), and gives every
// mutant the limit limit in whole milliseconds (#1090). The caller limits the
// unmutated tests' time now (#1102); the tests per mutant are #1094's input.
func TestPlan(t *testing.T) {
	mutants := []lang.Mutant{{ID: "a"}, {ID: "b"}, {ID: "c"}}

	// nil tests is all the package's tests; the limit is used as given.
	all := passoneplan.Plan(mutants, nil, 16*time.Second)
	want := []passoneplan.PlanEntry{
		{N: 1, ID: "a", LimitMs: 16000},
		{N: 2, ID: "b", LimitMs: 16000},
		{N: 3, ID: "c", LimitMs: 16000},
	}
	if !reflect.DeepEqual(all, want) {
		t.Errorf("all tests: got %+v, want %+v", all, want)
	}

	// the tests per mutant are carried through, under the limit given.
	per := passoneplan.Plan(mutants, [][]string{{"TestX"}, nil, {"TestY", "TestZ"}}, 12*time.Second)
	want2 := []passoneplan.PlanEntry{
		{N: 1, ID: "a", Tests: []string{"TestX"}, LimitMs: 12000},
		{N: 2, ID: "b", LimitMs: 12000},
		{N: 3, ID: "c", Tests: []string{"TestY", "TestZ"}, LimitMs: 12000},
	}
	if !reflect.DeepEqual(per, want2) {
		t.Errorf("tests per mutant: got %+v, want %+v", per, want2)
	}
}
