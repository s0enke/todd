package passoneplan

import (
	"reflect"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// Plan numbers the mutants from 1 in their order, gives each the limit in
// whole milliseconds, and the tests at its index; a mutant past the end of
// tests runs all the package's tests (#1090).
func TestPlanNumbersLimitsAndSelects(t *testing.T) {
	mutants := []lang.Mutant{{ID: "a"}, {ID: "b"}, {ID: "c"}}

	got := Plan(mutants, [][]string{{"TestA"}, {"TestB"}}, 1500*time.Millisecond)

	want := []PlanEntry{
		{N: 1, ID: "a", Tests: []string{"TestA"}, LimitMs: 1500},
		{N: 2, ID: "b", Tests: []string{"TestB"}, LimitMs: 1500},
		{N: 3, ID: "c", LimitMs: 1500},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Plan = %+v, want %+v", got, want)
	}
}
