package base

import (
	"errors"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
)

// The record keeps only content that is valid UTF-8 (roborev 2077): its
// JSON would change any other byte into U+FFFD, so such a file stays
// hash-only and takes git's blob or #1589's named path.
func TestAtHeadKeepsNoContentThatIsNotUTF8(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"bin.dat": "1\n"})
	files := map[string]string{"bin.dat": "\xff\xfe2\n"}
	r, _ := Next(toy.Toy{}, Record{}, files, Step{Allowed: true, Green: true, Judged: true})

	r = atHead(VCS, root, r, files)

	if _, err := r.File(root, "bin.dat"); !errors.Is(err, ErrNoContent) {
		t.Errorf("got %v, want %v", err, ErrNoContent)
	}
}
