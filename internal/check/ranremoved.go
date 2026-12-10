package check

import (
	"maps"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// ranRemoved are the units that ran a line the removal since the last
// green deleted (#1001), from the last green's map m: was and now are the
// production files changed since then, at the last green and now. It is
// derived, not stored, so it clears at the next green. ok is false unless
// each of them only deletes, as removal tells.
func ranRemoved(l lang.Language, m covcache.Cache, was, now map[string]string) (map[lang.UnitID]bool, bool) {
	if len(now) == 0 {
		return nil, false
	}
	ran := map[lang.UnitID]bool{}
	for f, content := range now {
		s := removal(l, m, f, []byte(was[f]), []byte(content), judge.State{})
		if !s.Deletion {
			return nil, false
		}
		maps.Copy(ran, s.RanDeleted)
	}
	return ran, true
}
