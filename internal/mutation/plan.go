package mutation

import (
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// PlanEntry is one mutant in a pass-one run plan (#1090): the mutant by its
// 1-based number n (its order in mutago's listing), the tests to run it
// against (empty: all the package's tests), and the limit a run of it stops
// at, a whole number of milliseconds, never 0.
type PlanEntry struct {
	N       int      `json:"n"`
	ID      string   `json:"mutant"`
	Tests   []string `json:"tests,omitempty"`
	LimitMs int64    `json:"limit_ms"`
}

// Plan is the pass-one run plan for mutants (#1090): each mutant by its
// 1-based number, against tests[i] (nil: all the package's tests), at Q84's
// limit for the unmutated tests' time t0.
func Plan(mutants []lang.Mutant, tests [][]string, t0 time.Duration) []PlanEntry {
	limit := runner.Limit(t0).Milliseconds()
	plan := make([]PlanEntry, len(mutants))
	for i, m := range mutants {
		plan[i] = PlanEntry{N: i + 1, ID: m.ID, LimitMs: limit}
		if i < len(tests) {
			plan[i].Tests = tests[i]
		}
	}
	return plan
}
