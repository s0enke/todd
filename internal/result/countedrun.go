package result

import (
	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/lang"
)

// countedRun is settledRun of the units plainCounted keeps: only a red that
// the units Counted dropped alone make red asks the base, with at, which of
// them pre-existed (#1514). A problem there is the problem, with r and cause
// as they were.
func countedRun(r lang.Result, cause string, units, counted map[lang.UnitID]bool, at func([]lang.Unit) (map[lang.UnitID]bool, string), again func([]lang.Unit) lang.Result) (lang.Result, string, string) {
	if settled, _ := base.Settled(r, cause, units, counted); settled != r {
		var problem string
		if counted, problem = plainCounted(units, counted, at); problem != "" {
			return r, cause, problem
		}
	}
	r, cause = settledRun(r, cause, units, counted, again)
	return r, cause, ""
}
