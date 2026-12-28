package cycle

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
)

// halfListed is a port that names one changed file and fails to list the
// others, as git whose list of the untracked files fails.
type halfListed struct{ oneChanged }

func (h halfListed) Changed(root, rev string) ([]string, error) {
	names, _ := h.oneChanged.Changed(root, rev)
	return names, errors.New("failed")
}

// A list that names only some of the changes is no proof that the code is
// unchanged (#2161): a file that it lacks may be new code.
func TestCodeUnchangedSinceNeedsTheWholeList(t *testing.T) {
	root := t.TempDir()
	fixture.WriteFile(t, filepath.Join(root, "notes.toy"), "# a note\n")

	if CodeUnchangedSince(halfListed{oneChanged{content: "# an older note\n"}}, toy.Toy{}, root, "HEAD") {
		t.Error("the list of the changes failed: got unchanged code")
	}
}
