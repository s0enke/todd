package mutation

import (
	"slices"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs"
)

// withCPU is of with a CPU time for each unit, so Caught can give the
// pass-one helper a CPU limit (#1791).
func withCPU(of func(lang.Mutant) []lang.Unit) func(lang.Mutant) []lang.Unit {
	return func(m lang.Mutant) []lang.Unit {
		units := slices.Clone(of(m))
		for i := range units {
			units[i].CPU = time.Second
		}
		return units
	}
}

// caughtWithCPU is Caught of units that have a CPU time.
func caughtWithCPU(v vcs.VCS, l lang.Language, c runner.Config, packages map[string]string, root string, files map[string]string, mutants []lang.Mutant, units func(lang.Mutant) []lang.Unit) ([]bool, string) {
	return caughtIn(v, l, c, packages, root, files, mutants, withCPU(units), nil, nil)
}
