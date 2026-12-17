package runner

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// A run of units may burn the CPU time of their map runs by Q84's rule
// (#1439); a unit the map has no CPU time for leaves the run without a CPU
// limit (zero), as does a run of no units.
func TestCPULimitTakesQ84sRuleOnTheUnitsCPUTime(t *testing.T) {
	for name, c := range map[string]struct {
		units []lang.Unit
		want  time.Duration
	}{
		"measured": {[]lang.Unit{{CPU: time.Second, Elapsed: 9 * time.Second}, {CPU: 2 * time.Second, Elapsed: 9 * time.Second}}, Limit(3 * time.Second)},
		"one not":  {[]lang.Unit{{CPU: time.Second}, {Elapsed: time.Second}}, 0},
		"none":     {nil, 0},
	} {
		t.Run(name, func(t *testing.T) {
			if got := CPULimit(c.units); got != c.want {
				t.Errorf("CPULimit = %v, want %v", got, c.want)
			}
		})
	}
}
