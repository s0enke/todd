package golang

import (
	"testing"
	"time"
)

// No test names give a pattern that selects no test, as before
// levelPattern built it (#1289).
func TestTestsFlagsWithNoTests(t *testing.T) {
	got := testsFlags(nil, time.Second)[1]

	want := "--todd-run=^()$"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
