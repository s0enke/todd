package refactor

import "testing"

// The confirmation runs on a copy that holds the last green's content of a
// changed file that is no code, from HEAD, as HEAD's hash is the record's
// (#1589, roborev 1984): test_keep reads data.txt as it was there, passes
// plainly, and confirms its kill.
func TestConfirmedAtLastGreenOfSetsBackAChangedDataFile(t *testing.T) {
	confirmed, problem := confirmedWithChangedDataAt(t, "1\n", "[ \"$(cat data.txt)\" = 1 ]")

	if problem != "" || len(confirmed) != 1 {
		t.Errorf("confirmed %v, problem %q; want the mutant: data.txt is 1 in the copy", confirmed, problem)
	}
}
