package refactor

import "testing"

// The last green's copy that the confirmation runs on keeps a changed file
// the record holds no content of, as on disk (#1589): test_keep needs
// data.txt, passes plainly on the copy and confirms its mutant.
func TestConfirmedAtLastGreenOfKeepsAChangedFileThatIsNoCode(t *testing.T) {
	confirmed, problem := confirmedWithChangedData(t, "[ -f data.txt ]")

	if problem != "" || len(confirmed) != 1 {
		t.Errorf("confirmed %v, problem %q; want the mutant: data.txt is in the copy", confirmed, problem)
	}
}
