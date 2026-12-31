package base

import (
	"testing"

	"github.com/s0enke/todd/internal/runner"
)

// The older map is gone before a start writes its own: if that write fails, no
// map of an older tree is beside the new record (#1700).
func TestSaveStartRemovesTheOlderMapFirst(t *testing.T) {
	root, repo, disk := startRepo(t)
	_, older := runner.Kept.LastGreen(root)
	fillKept(t)
	own := mapWith("test_own", add)

	saved := SaveStart(repo, listsWhile{script: "true"}, runner.LoadConfig(), root, disk, &own)

	if m, ok := runner.Kept.LastGreen(root); !older || !saved || ok {
		t.Errorf("an older map %v, saved %v, then the map %v (%v); want an older map, a saved record and no map", older, saved, m, ok)
	}
}
