package runner

import (
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/outcomes"
	"github.com/s0enke/todd/internal/vcs"
)

// Dirty is DirtyRun; stdout is always nil.
func Dirty(vcs vcs.VCS, l lang.Language, c Config, files map[string]string, shadow string, names []string) (r lang.Result, cause string, units map[lang.UnitID]bool, stdout []byte) {
	r, cause, units = DirtyRun(vcs, l, c, files, shadow, names)
	return r, cause, units, nil
}

// buildsCommand is the key in the store of "every package of the tree
// builds" (#1077): only a run by name, which builds them all, writes it.
func buildsCommand(func([]lang.Unit) time.Duration) []string { return []string{"builds"} }

// putBuilds stores that every package of the tree with files set builds
// (#1077), if a run by name that ended shows it.
func putBuilds(vcs vcs.VCS, c Config, files map[string]string, r lang.Result, cause string, exit int) {
	if showsBuild(r, cause, exit) {
		c.Outcomes.Start(vcs, c).Put(files, buildsCommand, outcomes.Outcome{Result: lang.Green})
	}
}
