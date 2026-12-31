package covcache

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
)

// The packages that embed are the rerun's, as the embedded files are: a run
// lists every package (#1528).
func TestMergeTakesTheRerunsEmbedding(t *testing.T) {
	got := covermap.Merge(lang.CoverageMap{Embedding: []string{"m/old"}}, lang.CoverageMap{Embedding: []string{"m/now"}})

	if want := []string{"m/now"}; !slices.Equal(got.Embedding, want) {
		t.Errorf("embedding %v, want %v", got.Embedding, want)
	}
}
