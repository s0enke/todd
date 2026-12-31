package outcomes

import (
	"testing"
	"time"
)

// A check counts its store lookups and their total time (#1591): each Get
// and each Report is one; a Put is none.
func TestCheckCountsLookups(t *testing.T) {
	var now time.Time
	tick := func() time.Time { // 1 ms from each reading to the next: each lookup takes 1 ms
		now = now.Add(time.Millisecond)
		return now
	}
	c := &Check{base: Run{Root: "/p", Tree: Tree{"a.go": "1111"}}, clock: tick}
	mutant := map[string]string{"a.go": "package a // mutant\n"}
	c.Get(mutant, goTestAll)
	c.Get(nil, goTestAll)
	c.ReportFrom(mutant, goTestAll)
	c.Put(mutant, goTestAll, Outcome{})
	c.PutReport(mutant, goTestAll, nil)

	if n, took := c.Lookups(); n != 3 || took != 3*time.Millisecond {
		t.Errorf("3 lookups: got %d in %v, want 3 in 3ms", n, took)
	}
	var off *Check
	if n, took := off.Lookups(); n != 0 || took != 0 {
		t.Errorf("no outcome cache: got %d in %v, want none", n, took)
	}
}
