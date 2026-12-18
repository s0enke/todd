package refactor

import "testing"

// A unit that failed only under coverage at the last green, and passes
// plainly there (#118), still confirms its kills (roborev 1429, #1505):
// test_a is marked failed in the map, passes plainly, and alone detects
// the mutant of line 2.
func TestAtLastGreenOfKeepsCoverageFailed(t *testing.T) {
	was, problem := lastGreenOfOne(t, "\t[ \"$(keep)\" = kept ]\n")

	if problem != "" || !was {
		t.Errorf("was %v, problem %q; want the mutant detected", was, problem)
	}
}
