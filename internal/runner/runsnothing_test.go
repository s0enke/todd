package runner

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// runsNothing fails t unless run, given a root where helper is a link to a
// directory outside and a command that would leave the file ran, gives the
// write error of helper/x, leaves no ran and keeps the file behind the link
// (#1480).
func runsNothing(t *testing.T, run func(root, ran string) error) {
	t.Helper()
	root, outside := setDir(t)
	linkAt(t, filepath.Join(root, "helper"), outside)
	ran := filepath.Join(t.TempDir(), "ran")

	if err := run(root, ran); !errors.Is(err, UnderLinkError{File: "helper/x", Link: "helper"}) {
		t.Errorf("got %v, want helper/x under the link helper", err)
	}
	if _, err := os.Stat(ran); !os.IsNotExist(err) {
		t.Errorf("the command ran (%v)", err)
	}
	holds(t, filepath.Join(outside, "x"), "now\n")
}

// underLink is a command that leaves the file ran, with its helper in the
// directory helper.
func underLink(ran string) *lang.Analysis {
	return &lang.Analysis{Files: map[string][]byte{"helper/x": []byte("x\n")}, Argv: []string{"touch", ran}}
}
