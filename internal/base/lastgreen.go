package base

import (
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
)

// LastGreenMap is the last green's map for a check with c (base.Map),
// moved to the tree as it is (#1026), through each production file changed
// since, which must only delete, or why it can't (base.GreenMap.Moved,
// #1331).
func LastGreenMap(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root string, since cycle.Base) (lang.CoverageMap, string) {
	return MapAgainst(kept, l, c, root, since).Moved(vcs)
}
