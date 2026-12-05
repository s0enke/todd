package check

import (
	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
)

// ranRemoved are the units that ran a line the removal since the last
// green deleted (#1001), from the last green's map m: was and now are the
// production files changed since then, at the last green and now.
func ranRemoved(l lang.Language, m covcache.Cache, was, now map[string]string) (map[[2]string]bool, bool) {
	return nil, false
}
