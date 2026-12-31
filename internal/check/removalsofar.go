package check

import (
	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
)

// removalSoFar is after with the facts of the removal since the last
// green, the edit of file to content included (#1003): whether every
// production file changed since then only deletes, and the units that ran
// a line one of them deleted. Its tests add up over the removal's edits.
func removalSoFar(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string, after judge.State) judge.State {
	since := base.For(vcs, l, root, c) // the last green (Q86), else T0 (#560)
	after.RanDeleted, after.Deletion = ranRemovedSince(kept, vcs, l, c, root, since, cycle.ChangedProduction(vcs, l, root, since, file, content))
	return after
}
