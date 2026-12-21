package mutation

import (
	"sync"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// counting is toy that counts its timing runs (UnitsCommand, before a
// mutant's own run turns on FirstFailure) and leaves every mutant green, so
// none is caught. Its mutant runs go through FirstFailureCommand, uncounted.
type counting struct {
	fingerprinted
	mu      *sync.Mutex
	timings *int
}

func (k counting) UnitsCommand(func([]lang.Unit) time.Duration, []lang.Unit) []string {
	k.mu.Lock()
	*k.timings++
	k.mu.Unlock()
	return []string{"true"}
}

func (k counting) FirstFailureCommand(func([]lang.Unit) time.Duration, []lang.Unit) []string {
	return []string{"true"}
}

func (counting) Parse([]byte) (lang.Result, string) { return lang.Green, "" }

// A confirmation closure times each distinct unit set once (#549, Q89):
// FirstConfirmed runs the lost one at a time, so without a shared timing each
// pays its own. Three mutants on the same unit set share one timing; a mutant
// on a different unit set times again, so the limit is not reused across sets.
func TestConfirmingTimesEachUnitSetOnce(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"calc.toy": "a() {\n\techo 1\n}\nb() {\n\techo 2\n}\nc() {\n\techo 3\n}\n",
	})
	var mu sync.Mutex
	timings := 0
	k := counting{mu: &mu, timings: &timings}
	c := runner.LoadConfig()
	m1 := lang.Mutant{File: "calc.toy", Line: 2, Mutator: "statement/remove", Diff: "@@ -2 +2 @@\n-\techo 1\n+:\n"}
	m2 := lang.Mutant{File: "calc.toy", Line: 5, Mutator: "statement/remove", Diff: "@@ -5 +5 @@\n-\techo 2\n+:\n"}
	m3 := lang.Mutant{File: "calc.toy", Line: 8, Mutator: "statement/remove", Diff: "@@ -8 +8 @@\n-\techo 3\n+:\n"}
	same := func(lang.Mutant) []lang.Unit { return []lang.Unit{{Package: ".", Test: "test_x"}} }
	other := func(lang.Mutant) []lang.Unit { return []lang.Unit{{Package: ".", Test: "test_y"}} }

	confirm := Confirming(toddignore.VCS, k, c, root, nil)
	for _, m := range []lang.Mutant{m1, m2, m3} {
		if _, problem := confirm([]lang.Mutant{m}, same); problem != "" {
			t.Fatalf("confirm %v: %s", m, problem)
		}
	}
	if timings != 1 {
		t.Errorf("timed %d times for the same unit set, want 1: the three confirmations share it", timings)
	}

	if _, problem := confirm([]lang.Mutant{m1}, other); problem != "" {
		t.Fatalf("confirm on another unit set: %s", problem)
	}
	if timings != 2 {
		t.Errorf("timed %d times, want 2: a new unit set is timed again, not reused", timings)
	}
}
