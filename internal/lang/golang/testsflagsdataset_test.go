package golang

import (
	"testing"
	"time"
)

// A data set runs alone: testsFlags gives one -run pattern per go test call
// of runGroups (#1292), so [TestA, TestCase/a] runs TestCase/a and no other
// data set of TestCase.
func TestTestsFlagsRunsADataSetAlone(t *testing.T) {
	got := testsFlags([]string{"TestA", "TestCase/a"}, time.Second)[1]

	if want := "--todd-run=^(TestA)$ ^(TestCase)$/^(a)$"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
