package golang

import (
	"testing"
	"time"
)

// A test name with a regexp metacharacter, like a subtest ending in ")",
// is quoted in the -run pattern (#1289): unquoted, it closes the group
// early and the test binary rejects the pattern. The whole name stays in
// the one group: cut to its parent, it would run the parent's other data
// sets, failing ones too (roborev 713).
func TestTestsFlagsQuotesTheNames(t *testing.T) {
	got := testsFlags([]string{"TestA", "TestCase/lines_ending_in_)"}, time.Second)[1]

	want := `--todd-run=^(TestA|TestCase/lines_ending_in_\))$`
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
