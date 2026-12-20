package bracket

import (
	"testing"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/gittest"
)

// AtHead and cycle.Rev.File read the same blob, and differ on a path that
// is a dir at HEAD (#1635): git show lists the tree, git cat-file blob
// gives none. Content that is the listing is not HEAD's.
func TestAtHeadOfADirAtHeadIsNotItsListing(t *testing.T) {
	root := gittest.Repo(t, map[string]string{"d/a.go": "package d\n"})
	listing, err := cycle.Rev("HEAD").File(root, "d")
	if err != nil {
		t.Fatal(err)
	}

	if git.AtHead(root, "d", listing) {
		t.Errorf("AtHead = true for the listing %q of a dir, want false", listing)
	}
}
