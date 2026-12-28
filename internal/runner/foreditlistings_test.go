package runner

import (
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
)

// Each edit check keeps its own dependency listings (#1834): what a listing
// reads outside the tree may change between two checks.
func TestForEditKeepsListingsPerCheck(t *testing.T) {
	one := ForEditOf(git.Adapter{}, Config{}, toy.Toy{}, "proj")
	two := ForEditOf(git.Adapter{}, one, toy.Toy{}, "proj")

	if one.Listings == nil || two.Listings == nil || one.Listings == two.Listings {
		t.Errorf("listings %p and %p, want two of their own", one.Listings, two.Listings)
	}
}
