package runwire

import (
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runport"
	"github.com/s0enke/todd/internal/vcs"
)

// CoverageRun is CoverageMap that also runs units, every unit if all, in
// the same run as the map's stale units, each once (Q91, #548). ran are
// the units this run gave results for: their pass or fail is the tree's.
// A run killed at the test timeout is timedOut with a problem.
func CoverageRun(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, units []lang.Unit, all bool) (m lang.CoverageMap, ran []lang.Unit, timedOut bool, problem string) {
	a := Maps(vcs, l, c).Map(runport.MapQ{Tree: runport.Tree{Root: root, Files: files}, Also: units, All: all})
	return a.Map, a.Ran, a.TimedOut, a.Problem
}

// CoverageMap runs each test unit alone with coverage in a shadow copy of
// root (with files set) and returns the code each one ran. Any failure is
// one problem: the map is all or nothing; timedOut says the run was killed
// at the test timeout. The map is cached (#145): only the units the
// changes since the cached map may affect run again.
func CoverageMap(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string) (m lang.CoverageMap, timedOut bool, problem string) {
	m, _, timedOut, problem = CoverageRun(vcs, l, c, root, files, nil, false)
	return m, timedOut, problem
}

// UnitsMap is CoverageMap without telling a timeout apart.
func UnitsMap(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string) (lang.CoverageMap, string) {
	m, _, problem := CoverageMap(vcs, l, c, root, files)
	return m, problem
}
