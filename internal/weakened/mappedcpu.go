package weakened

import (
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// mappedCPU is the CPU time of test name of package pkg in cov, the sum of
// its data sets' (#156); zero when one of them was not measured (#1791).
func mappedCPU(cov lang.CoverageMap, pkg, name string) time.Duration {
	var sum time.Duration
	for _, u := range cov.Units {
		if u.Package != pkg || lang.TopTest(u.Test) != name {
			continue
		}
		if u.CPU == 0 {
			return 0
		}
		sum += u.CPU
	}
	return sum
}
