package runwire

import (
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
)

// CoverageMap is the answer of Maps for root with files set, in the form
// the tests of this package read it.
func CoverageMap(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string) (m lang.CoverageMap, timedOut bool, problem string) {
	a := runner.Maps(runner.Kept, vcs, l, c).Map(testrun.MapQ{Root: root, Files: files})
	return a.Map, a.TimedOut, a.Problem
}
