// Package result is the test result of a project's tree before an edit, or
// with an edit's files set, run in a shadow copy (Q59, ADR 0007).
package cached

import "github.com/s0enke/todd/internal/covcache"

func SaveHead(root string, cached covcache.Cache) {
	_ = covcache.SaveHead(root, cached)
}
