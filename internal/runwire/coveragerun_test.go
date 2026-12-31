package runwire

import (
	"os"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs"
)

// coverageRun is CoverageMap that also runs units, every unit if all, in
// the same run as the map's stale units, each once (Q91, #548). ran are
// the units this run gave results for: their pass or fail is the tree's.
// A run killed at the test timeout is timedOut with a problem.
func coverageRun(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, units []lang.Unit, all bool) (m lang.CoverageMap, ran []lang.Unit, timedOut bool, problem string) {
	shadow, problem := runner.ShadowWith(vcs, root, files, runner.VendorOf(l)...)
	if problem != "" {
		return lang.CoverageMap{}, nil, false, problem
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	m, _, ran, timedOut, problem = runner.CoverageRunIn(runner.Kept, vcs, l, c, root, shadow, files, units, all)
	return m, ran, timedOut, problem
}
