package runner

import (
	"time"

	"github.com/s0enke/todd/internal/lang"
)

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
	limit := (2*sum + 10*time.Second).Round(time.Second)
	c.UnitTimeout = limit.String()
	if plain, _ := time.ParseDuration(c.TestTimeout); limit > plain {
		c.TestTimeout = c.UnitTimeout
	}
	return c
}
