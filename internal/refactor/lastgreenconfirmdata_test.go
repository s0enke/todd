package refactor

import "testing"

// In the confirmation phase each unit runs plainly on the last green's
// copy first (#1589): test_keep passed while mapped, but it reads data.txt,
// which changed since and stays as on disk in the copy, so it fails there
// with no mutant and confirms no kill.
func TestConfirmedAtLastGreenOfLeavesOutAUnitFailingPlainly(t *testing.T) {
	confirmed, problem := confirmedWithChangedData(t, "[ \"$(cat data.txt)\" = 1 ]")

	if problem != "" || len(confirmed) != 0 {
		t.Errorf("confirmed %v, problem %q; want none: test_keep fails on the copy with no mutant", confirmed, problem)
	}
}
