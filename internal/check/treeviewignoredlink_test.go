package check

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// An ignored path of the project that lies behind a link in the judged dir is
// none of the dir's (#1963): copyIgnored put no file there, so what is behind
// the link is the judged tree's own, and it would get into the base (roborev
// 4297).
func TestTreeViewIgnoredBehindNoLink(t *testing.T) {
	project, _ := vcstest.State{Ignored: []string{"d/skip", "d/sub/skip", "none/skip", "own/sub/env"}}.Memory(t, "/repo")
	v := treeView{VCS: nothingChangedIn{project}, dir: t.TempDir(), root: "/repo"}
	fixture.WriteFile(t, filepath.Join(v.dir, "real", "skip"), "s\n")
	fixture.WriteFile(t, filepath.Join(v.dir, "real", "sub", "skip"), "s\n")
	fixture.WriteFile(t, filepath.Join(v.dir, "own", "sub", "env"), "e\n")
	linkTo(t, filepath.Join(v.dir, "d"), "real")

	got, err := v.Ignored(v.dir)
	if want := []string{"own/sub/env"}; err != nil || !slices.Equal(got, want) {
		t.Errorf("Ignored = %q, %v; want %q", got, err, want)
	}
}
