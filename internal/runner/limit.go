package runner

import (
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// Limit is how long a run expected to take expected may go on: twice that
// plus 10 s, rounded to the second (Q84). It is todd's one limit rule.
func Limit(expected time.Duration) time.Duration {
	return (2*expected + 10*time.Second).Round(time.Second)
}

// CPULimit is how much CPU time a run of units may burn: Q84's rule on the
// sum of their CPU times in the coverage map (#1439). Zero, no CPU limit,
// when a unit has none or there are no units.
func CPULimit(units []lang.Unit) time.Duration {
	var sum time.Duration
	for _, u := range units {
		if u.CPU == 0 {
			return 0
		}
		sum += u.CPU
	}
	if sum == 0 {
		return 0
	}
	return Limit(sum)
}

// UnitsLimit is c for a pass-2 run of units: the test runner stops at twice
// their times in the coverage map plus 10 s (#396), as caught's limit (#335)
// but without a timing run. The watchdog follows that limit when it is
// longer than the plain timeout. A unit the map has not timed keeps the
// plain timeout.
func UnitsLimit(c Config, units []lang.Unit) Config {
	var sum time.Duration
	for _, u := range units {
		if u.Elapsed <= 0 {
			return c
		}
		sum += u.Elapsed
	}
	limit := Limit(sum)
	c.UnitTimeout = limit
	c.TestTimeout = max(c.TestTimeout, limit)
	return c
}
