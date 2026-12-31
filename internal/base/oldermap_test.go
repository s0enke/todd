package base

import (
	"testing"

	"github.com/s0enke/todd/internal/runner"
)

// asksOlder is listsWhile that notes whether a map of the last green is kept
// while the deps are listed.
type asksOlder struct {
	listsWhile
	root  string
	older *bool
}

func (a asksOlder) ParseDeps(out []byte) (map[string][]string, error) {
	_, *a.older = runner.Kept.LastGreen(a.root)
	return a.listsWhile.ParseDeps(out)
}

// The older map is gone before a start lists the deps and writes its own map:
// if that write fails, no map of an older tree is beside the new record (#1700).
func TestSaveStartRemovesTheOlderMapFirst(t *testing.T) {
	root, repo, disk := startRepo(t)
	_, older := runner.Kept.LastGreen(root)
	fillKept(t)
	own := mapWith("test_own", add)
	during := true // stays true if nothing lists the deps

	saved := SaveStart(repo, asksOlder{listsWhile{script: "true"}, root, &during}, runner.LoadConfig(), root, disk, &own)

	if m, ok := runner.Kept.LastGreen(root); !older || during || !saved || ok {
		t.Errorf("an older map %v, during the listing %v, saved %v, then the map %v (%v); want an older map, none during the listing, a saved record and no map", older, during, saved, m, ok)
	}
}
