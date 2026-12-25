package refactor

import (
	"strings"
	"testing"
)

// A test file new since the last green is an edit from an empty one
// (#1417) and hides no loss in the changed test files after it (#1192,
// #1554): here the new file sorts before b_test.toy, the file that lost the
// weakened test.
func TestLastGreenJudgesPastANewTestFile(t *testing.T) {
	got := judgedWithMovedTest(t, "a_moved_test.toy")

	if got.Cause != "test-weakened" || !strings.Contains(got.Reason, "keep.toy:2") {
		t.Errorf("got %+v, want test-weakened naming keep.toy:2", got)
	}
}
