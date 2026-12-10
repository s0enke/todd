package result

import (
	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/lang"
)

// settledRun is base.Settled of a run's result r with cause, given its units
// and those Counted keeps. A red that only pre-existing failures make red is
// green only when again, a run of base.Rerun's units, is green: else the
// package fails outside its tests (#1218). ponytail: a package with no
// counted unit beside its pre-existing failures runs nothing again.
func settledRun(r lang.Result, cause string, units, counted map[[2]string]bool, again func([]lang.Unit) lang.Result) (lang.Result, string) {
	settled, cause := base.Settled(r, cause, units, counted)
	if settled == r {
		return r, cause
	}
	if rerun := base.Rerun(units, counted); len(rerun) > 0 && again(rerun) != lang.Green {
		return lang.Red, "package-failed"
	}
	return settled, cause
}
