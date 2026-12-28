package check

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/vcs"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// nothingChangedIn is a port that finds no change in any dir.
type nothingChangedIn struct{ vcs.VCS }

func (nothingChangedIn) ChangedIn(string, string, string, string) ([]string, error) {
	return nil, nil
}

// An ignored path of the project that the judged dir lacks, as one todd could
// not copy there, is none of the dir's (#1963).
func TestTreeViewIgnoredWithoutWhatTheDirLacks(t *testing.T) {
	project, _ := vcstest.State{Ignored: []string{"env", "gone"}}.Memory(t, "/repo")
	v := treeView{VCS: nothingChangedIn{project}, dir: t.TempDir(), root: "/repo"}
	fixture.WriteFile(t, filepath.Join(v.dir, "env"), "e\n")

	got, err := v.Ignored(v.dir)
	if want := []string{"env"}; err != nil || !slices.Equal(got, want) {
		t.Errorf("Ignored = %q, %v; want %q", got, err, want)
	}
}
