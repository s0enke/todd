package runner

import (
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
)

// An edit's check finds its changes against T0 without a record (Q86,
// #560).
func TestForEditT0(t *testing.T) {
	if !ForEditOf(git.Adapter{}, Config{}, toy.Toy{}, "proj").T0 {
		t.Error("no T0; want T0 for an edit's check")
	}
}
