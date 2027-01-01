package result

import (
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// settledRun is base.Settled of a run's result r with cause, given its units
// and those Counted keeps. A red that only pre-existing failures make red is
// green only when again, a run of base.Rerun's units, is green: else the
// package fails outside its tests (#1218). ponytail: a package with no
// counted unit beside its pre-existing failures runs nothing again.
func settledRun(r lang.Result, cause string, units, counted map[lang.UnitID]bool, again func([]lang.Unit) lang.Result) (lang.Result, string) {
	settled, cause := base.Settled(r, cause, units, counted)
	if settled == r {
		return r, cause
	}
	if rerun := base.Rerun(units, counted); len(rerun) > 0 && again(rerun) != lang.Green {
		return lang.Red, "package-failed"
	}
	return settled, cause
}

// rerunIn is settledRun's again for a run in shadow, with a metrics line, so
// the log shows how often it runs (#1218).
func rerunIn(l lang.Language, c runner.Config, shadow string) func([]lang.Unit) lang.Result {
	return func(units []lang.Unit) lang.Result {
		start := time.Now()
		r, _, _, problem := runner.Tests(l, c, shadow, units)
		c.Emit(domainevent.RerunRan{Units: len(units), Result: r.String(), Took: time.Since(start), Problem: problem})
		return r
	}
}
