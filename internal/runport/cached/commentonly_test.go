package cached

import (
	"github.com/s0enke/todd/internal/staleness"
	"testing"
)

// A comment or format edit changes a production file's content but not
// its Shape (Q85): no skeleton, function body or import changed, so no
// unit ran changed code and none is stale (#1006).
func TestStaleCommentOnly(t *testing.T) {
	now := keptOfCalc().Tree
	now.Files["calc.go"] = "h2" // new content, the same shape

	stale, all := staleness.StaleThrough(keptOfCalc(), now, "", nil)

	if len(stale) != 0 || all {
		t.Errorf("stale %v, all %v; want none", stale, all)
	}
}
