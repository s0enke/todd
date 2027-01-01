package outcomes

import (
	"strings"
	"testing"
	"time"
)

// The lookups of the checks Production derives count on the check they
// come from (roborev 2956): the detection map's lookups are part of the
// check's.
func TestProductionLookupsCountOnTheCheck(t *testing.T) {
	var now time.Time
	tick := func() time.Time { // 1 ms from each reading to the next
		now = now.Add(time.Millisecond)
		return now
	}
	test := func(path string) bool { return strings.HasSuffix(path, "_test.go") }
	c := &Check{base: Run{Root: "/p", Tree: Tree{"a.go": "1111", "a_test.go": "2222"}}, clock: tick}

	p := c.Production(test)
	p.ReportFrom(nil, goTestAll)
	p.Production(test).Get(nil, goTestAll)
	c.Get(nil, goTestAll)

	if n, took := c.Lookups(); n != 3 || took != 3*time.Millisecond {
		t.Errorf("3 lookups, 2 of them in derived checks: got %d in %v, want 3 in 3ms", n, took)
	}
}
