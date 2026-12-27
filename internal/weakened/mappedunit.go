package weakened

import "github.com/s0enke/todd/internal/lang"

// mappedUnit is test name of package pkg as cov has it, for a run on cov's
// tree: the time and the CPU time are the sums of its data sets' (#156), each
// zero when one of them has none (#1791); it failed if one of them failed.
func mappedUnit(cov lang.CoverageMap, pkg, name string) lang.Unit {
	unit := lang.Unit{Package: pkg, Test: name}
	timed, measured := true, true
	for _, u := range cov.Units {
		if u.Package != pkg || lang.TopTest(u.Test) != name {
			continue
		}
		unit.Elapsed += u.Elapsed
		unit.CPU += u.CPU
		unit.Failed = unit.Failed || u.Failed
		timed, measured = timed && u.Elapsed != 0, measured && u.CPU != 0
	}
	if !timed {
		unit.Elapsed = 0
	}
	if !measured {
		unit.CPU = 0
	}
	return unit
}
