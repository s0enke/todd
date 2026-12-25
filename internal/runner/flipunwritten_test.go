package runner

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
)

// flipperUnderLink is flipper whose helper lies in the directory helper and
// whose command leaves the file ran.
type flipperUnderLink struct {
	flipper
	ran string
}

func (f flipperUnderLink) FlipCommand(string, map[string][]string) *lang.Analysis {
	return &lang.Analysis{Files: map[string][]byte{"helper/x": []byte("x\n")}, Argv: []string{"touch", f.ran}}
}

// A helper that can't be written, here under a link of the project, stops the
// flip analysis before its command starts (#1480).
func TestFlipRunsNothingOnAWriteError(t *testing.T) {
	t.Parallel()
	root, outside := setDir(t)
	linkAt(t, filepath.Join(root, "helper"), outside)
	ran := filepath.Join(t.TempDir(), "ran")

	got, err := Flip(git.Adapter{}, flipperUnderLink{ran: ran}, ConfigFrom(nil), root, nil)("pkg", nil)

	if got != nil || !errors.Is(err, UnderLinkError{File: "helper/x", Link: "helper"}) {
		t.Errorf("got %v (%v), want helper/x under the link helper", got, err)
	}
	if _, err := os.Stat(ran); !os.IsNotExist(err) {
		t.Errorf("the command ran (%v)", err)
	}
	holds(t, filepath.Join(outside, "x"), "now\n")
}
