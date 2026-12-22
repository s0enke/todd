package refactor

import (
	"strings"
	"testing"
)

// A test file new since the last green is passed over, and the changed
// test files after it are still judged (#1192, #1554): here the new file
// sorts before b_test.toy, the file that lost the weakened test.
func TestLastGreenJudgesPastANewTestFile(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	got := judgedWithMovedTest(t, "a_moved_test.toy")

	if got.Cause != "test-weakened" || !strings.Contains(got.Reason, "keep.toy:2") {
		t.Errorf("got %+v, want test-weakened naming keep.toy:2", got)
	}
}
