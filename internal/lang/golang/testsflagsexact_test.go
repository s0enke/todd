package golang

import (
	"testing"
	"time"
)

// Each data set runs exactly (roborev 767): a pattern per data set, each of
// its levels whole, so nested data sets of one parent neither cross (TestT/a/y,
// TestT/b/x) nor cut to a shallower level (TestT/b/z). A selection wider than
// the given units can give a false allow in refactor.RemovalStep.
func TestTestsFlagsSelectsExactlyTheDataSets(t *testing.T) {
	for _, c := range []struct {
		tests []string
		want  string
	}{
		{[]string{"TestT/a/x", "TestT/b/y"}, "--todd-run=^(TestT)$/^(a)$/^(x)$ ^(TestT)$/^(b)$/^(y)$"},
		{[]string{"TestT/a", "TestT/b/x"}, "--todd-run=^(TestT)$/^(a)$ ^(TestT)$/^(b)$/^(x)$"},
	} {
		if got := testsFlags(c.tests, time.Second)[1]; got != c.want {
			t.Errorf("%q: got %s, want %s", c.tests, got, c.want)
		}
	}
}
