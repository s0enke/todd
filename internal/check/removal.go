package check

import (
	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// removal is after with the facts of a removal (#1000) for the edit of
// file from old to new, from the last green's map m.
func removal(l lang.Language, m covcache.Cache, file string, old, new []byte, after judge.State) judge.State {
	return after
}
