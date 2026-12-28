package check

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/vcs"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// noChangedIn cannot tell what changed in a dir, as git with no temp dir.
type noChangedIn struct{ vcs.VCS }

func (noChangedIn) ChangedIn(string, string, string, string) ([]string, error) {
	return nil, errors.New("no temp dir")
}

// With the changes of the judged dir unknown, no ignored file is named
// (#1963): one that is a change would get into the base (roborev 4228).
func TestTreeViewIgnoredWithoutTheChanges(t *testing.T) {
	project, _ := vcstest.State{Ignored: []string{"env"}}.Memory(t, "/repo")
	v := treeView{VCS: noChangedIn{project}, dir: t.TempDir(), root: "/repo"}
	fixture.WriteFile(t, filepath.Join(v.dir, "env"), "e\n")

	if got, err := v.Ignored(v.dir); len(got) != 0 || err == nil {
		t.Errorf("Ignored = %q, %v; want none and an error", got, err)
	}
}
