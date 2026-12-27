package runner

import (
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
)

// DirtyRun is the dirty-tests run of names in shadow, a shadow copy with
// files set (Q59): the port's answer (Results) for them, stored or run. The
// run builds every package, as one run of all of them would.
func DirtyRun(vcs vcs.VCS, l lang.Language, c Config, files map[string]string, shadow string, names []string) (r lang.Result, cause string, units map[lang.UnitID]bool) {
	a := Results(vcs, l, c).Named(testrun.NamedQ{Files: files, Names: names, Dir: shadow})
	return a.Result, a.Cause, a.Units
}
