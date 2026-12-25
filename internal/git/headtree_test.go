package git

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// A path that is a dir at HEAD has no content there (#1635): git show lists
// the tree, git cat-file blob gives none. Content that is the listing is
// not HEAD's.
func TestAtHeadOfADirAtHeadIsNotItsListing(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"d/a.go": "package d\n"})
	listing := fixture.GitRaw(t, root, "show", "HEAD:./d")

	if AtHead(root, "d", []byte(listing)) {
		t.Errorf("AtHead = true for the listing %q of a dir, want false", listing)
	}
}
