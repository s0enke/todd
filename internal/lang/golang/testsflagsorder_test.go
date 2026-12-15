package golang

import (
	"testing"
	"time"
)

// The data sets' patterns do not follow the input order (roborev 770): the
// units come from a map, and the wrapper stops at the first failing pattern,
// so the order decides between killed and timed out. A duplicate runs once.
func TestTestsFlagsSortsTheDataSets(t *testing.T) {
	want := "--todd-run=^(TestT)$/^(a)$/^(x)$ ^(TestT)$/^(b)$/^(y)$"
	for _, tests := range [][]string{
		{"TestT/b/y", "TestT/a/x"},
		{"TestT/a/x", "TestT/b/y", "TestT/a/x"},
	} {
		if got := testsFlags(tests, time.Second)[1]; got != want {
			t.Errorf("%q: got %s, want %s", tests, got, want)
		}
	}
}
