package staleness

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
)

// Merge takes the re-run's embedded files (#863): a Go re-run lists those
// of every package, so an embed added since the cached map counts at once,
// and one removed no longer does.
func TestMergeTakesTheRerunsEmbedded(t *testing.T) {
	old := lang.CoverageMap{Unseen: []string{"a/gone.txt"}}
	rerun := lang.CoverageMap{Unseen: []string{"b/main.go"}}

	got := covermap.Merge(old, rerun)

	if !slices.Equal(got.Unseen, rerun.Unseen) {
		t.Errorf("got %v, want %v", got.Unseen, rerun.Unseen)
	}
}
