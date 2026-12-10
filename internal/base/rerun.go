package base

import "github.com/s0enke/todd/internal/lang"

// Rerun are the counted units of each package that has a unit counted
// toward no result (#1218): go test gives a package that fails outside its
// tests the same events when one of its tests fails, so only a run without
// the pre-existing failures tells whether the package still fails.
func Rerun(units, counted map[lang.UnitID]bool) []lang.Unit {
	dropped := map[string]bool{}
	for u := range units {
		if _, ok := counted[u]; !ok {
			dropped[u[0]] = true
		}
	}
	var rerun []lang.Unit
	for u := range counted {
		if dropped[u[0]] {
			rerun = append(rerun, lang.Unit{Package: u[0], Test: u[1]})
		}
	}
	return rerun
}
