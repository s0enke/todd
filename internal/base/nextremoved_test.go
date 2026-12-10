package base

import (
	"testing"

	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// A deleted file (Removed) is not in the next record: neither its path nor
// the marker as content (#1222).
func TestNextRemoved(t *testing.T) {
	next, _ := Next(toy.Toy{}, Record{}, map[string]string{"calc_test.toy": runner.Removed}, Step{})

	if len(next.Files) != 0 || len(next.Contents) != 0 {
		t.Errorf("got %v, %v; want an empty record", next.Files, next.Contents)
	}
}
