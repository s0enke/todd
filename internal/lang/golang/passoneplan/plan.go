package passoneplan

import (
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// PlanEntry is one mutant in a pass-one run plan (#1090): the mutant by its
// 1-based number n (its order in mutago's listing), the tests to run it
// against (empty: all the package's tests), and the limit a run of it stops
// at, a whole number of milliseconds.
type PlanEntry struct {
	N       int      `json:"n"`
	ID      string   `json:"mutant"`
	Tests   []string `json:"tests,omitempty"`
	Runs    []string `json:"runs,omitempty"`
	LimitMs int64    `json:"limit_ms"`
	// CPULimitMs is the CPU time a run of it may burn, from its tests' CPU
	// times in the map (#1439); zero: none, the helper measures one.
	CPULimitMs int64 `json:"cpu_limit_ms,omitempty"`
	// Pkg is the mutant's own package, when it is not the tested one (#1148).
	Pkg string `json:"pkg,omitempty"`
	// ChildRuns are the patterns of its tests that reach it through a child
	// process, which Runs leaves out (#1740).
	ChildRuns []string `json:"child_runs,omitempty"`
}

// Plan is the pass-one run plan for mutants (#1090): each mutant by its
// 1-based number, against tests[i] (nil: all the package's tests), each run
// stopped at limit. The caller limits the unmutated tests' time (#1102).
func Plan(mutants []lang.Mutant, tests [][]string, limit time.Duration) []PlanEntry {
	ms := limit.Milliseconds()
	plan := make([]PlanEntry, len(mutants))
	for i, m := range mutants {
		plan[i] = PlanEntry{N: i + 1, ID: m.ID, LimitMs: ms}
		if i < len(tests) {
			plan[i].Tests = tests[i]
		}
	}
	return plan
}
