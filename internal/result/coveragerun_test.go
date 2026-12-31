package result

import (
	"os"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs"
)

// coverageRun is chosenRun of units a test names, against the last green's
// map: choose's own choice names the units the map says. c is config() or
// differs from it only outside the environment; its clock is for the run,
// so the map's fingerprint takes config()'s.
func coverageRun(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, units []lang.Unit) (ran []lang.Unit, timedOut bool, problem string) {
	from, known := base.Map(runwire.Kept, l, config(), root)                   // before the run: a check of another session may move it meanwhile
	own, problem := runner.ShadowWith(vcs, root, files, runner.VendorOf(l)...) // no test ran in it yet
	if problem != "" {
		return nil, false, problem
	}
	defer func() { _ = os.RemoveAll(own) }()
	wide := known && covermap.Wide(covermap.Weight(units, from.Map), len(from.Map.Units)) // no map: nothing says how wide the run is
	return chosenRun(runwire.Kept, vcs, l, c, root, files, choice{units: units, from: from, lastGreen: len(from.Map.Units), wide: wide, dir: own})
}
