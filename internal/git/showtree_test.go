package git

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// A path that is a directory at rev is no file there: an error, and not the
// tree's listing (#1534).
func TestShowOfADirAtRevFails(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"d/a.txt": "a\n"})

	if got, err := show("HEAD", "d", root); err == nil {
		t.Errorf("got %q and no error, want an error", got)
	}
}
