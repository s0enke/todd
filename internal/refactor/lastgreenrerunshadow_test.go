package refactor

import "testing"

// The plain rerun of a unit that failed while mapped leaves the last
// green's tree as it was (roborev 1435): test_a caches its first run in a
// file and passes on every later run that finds it, so a rerun in the
// tree itself would hide the mutant from the mutant runs that copy it.
func TestAtLastGreenOfRerunLeavesTree(t *testing.T) {
	was, problem := lastGreenOfOne(t, "\t[ -f cached ] && return 0\n\t: > cached\n\t[ \"$(keep)\" = kept ]\n")

	if problem != "" || !was {
		t.Errorf("was %v, problem %q; want the mutant detected", was, problem)
	}
}
