package base

import (
	"errors"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// The record keeps only content that is valid UTF-8 (roborev 2077): its
// JSON would change any other byte into U+FFFD, so such a file stays
// hash-only and takes git's blob or #1589's named path.
func TestAtHeadKeepsNoContentThatIsNotUTF8(t *testing.T) {
	root := t.TempDir()
	m, _ := vcstest.State{Tracked: []string{"bin.dat"}, Content: map[string]string{"bin.dat": "1\n"}}.Memory(t, root)
	files := map[string]string{"bin.dat": "\xff\xfe2\n"}
	r, _ := Next(toy.Toy{}, Record{}, files, Step{Allowed: true, Green: true, Judged: true})

	r = atHead(m, root, r, files)

	if _, err := r.FileBy(git.Adapter{}, root, "bin.dat"); !errors.Is(err, ErrNoContent) {
		t.Errorf("got %v, want %v", err, ErrNoContent)
	}
}
