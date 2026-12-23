package check

import (
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/judge"
)

// A removal without a map of the last green, e.g. after an environment
// change, says so, not that the file differs from the last green (#1833).
func TestRemovalWithoutAMap(t *testing.T) {
	got := removal(staleDeleter{}, covcache.Cache{}, "calc.go", []byte("old"), []byte("new"), judge.State{})

	if !got.RemovalUnmapped || got.RemovalStale != "" || got.RemovalJudged {
		t.Errorf("got unmapped %v, stale %q, judged %v; want true, none, false", got.RemovalUnmapped, got.RemovalStale, got.RemovalJudged)
	}
}
