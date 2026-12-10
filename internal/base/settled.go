package base

import (
	"maps"
	"slices"

	"github.com/s0enke/todd/internal/lang"
)

// Settled is a run's result r with cause, given its units and those of them
// Counted keeps: a red run whose failures were all pre-existing is green
// (#561). Amber stays: a panic or a build failure is no test's result. So
// does a red with a cause: a package's failure outside its tests (#1214).
func Settled(r lang.Result, cause string, units, counted map[lang.UnitID]bool) (lang.Result, string) {
	if r == lang.Red && cause == "" && slices.Contains(slices.Collect(maps.Values(units)), false) && !slices.Contains(slices.Collect(maps.Values(counted)), false) {
		return lang.Green, ""
	}
	return r, cause
}
