package covcache

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// Merge takes the re-run's embedded files (#863): a Go re-run lists those
// of every package, so an embed added since the cached map counts at once,
// and one removed no longer does.
func TestMergeTakesTheRerunsEmbedded(t *testing.T) {
	old := lang.CoverageMap{Embedded: []string{"a/gone.txt"}}
	rerun := lang.CoverageMap{Embedded: []string{"b/main.go"}}

	got := Merge(old, rerun)

	if !slices.Equal(got.Embedded, rerun.Embedded) {
		t.Errorf("got %v, want %v", got.Embedded, rerun.Embedded)
	}
}
