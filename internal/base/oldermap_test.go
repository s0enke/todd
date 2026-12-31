package base

import (
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/runner"
)

// The older map is gone before a start writes its own: if that write fails, no
// map of an older tree is beside the new record (#1700). The dependency
// command runs between the two, and fails if the older map is there.
func TestSaveStartRemovesTheOlderMapFirst(t *testing.T) {
	root, repo, disk := startRepo(t)
	t.Setenv("TODD_EXEC", "") // the command reads the cache of this process
	path, err := covcache.Path(root, mapFile)
	if err != nil {
		t.Fatal(err)
	}
	own := mapWith("test_own", add)

	saved := SaveStart(repo, listsWhile{script: "test ! -e '" + path + "'"}, runner.LoadConfig(), root, disk, &own)

	if m, ok := covcache.Read[covermap.Cache](root, mapFile); !saved || !ok || m.Deps == nil {
		t.Errorf("saved %v, map %v (%v); want one with deps: the older map gone before them", saved, m, ok)
	}
}
