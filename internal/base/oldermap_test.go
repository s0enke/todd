package base

import (
	"testing"

	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun"
)

// asksOlder is listsWhile that notes whether kept has a map of the last green
// just before the deps are listed.
type asksOlder struct {
	listsWhile
	kept  testrun.KeptMaps
	root  string
	older *bool
}

func (a asksOlder) DepsCommand() []string {
	_, *a.older = a.kept.LastGreen(a.root)
	return a.listsWhile.DepsCommand()
}

// The older map is gone before a start lists the deps and writes its own map:
// if that write fails, no map of an older tree is beside the new record (#1700).
func TestSaveStartRemovesTheOlderMapFirst(t *testing.T) {
	root, repo, disk := startRepo(t)
	full := keptFull{runwire.Kept}
	_, older := full.LastGreen(root)
	own := mapWith("test_own", add)
	during := true // stays true if nothing lists the deps

	saved := SaveStart(full, repo, asksOlder{listsWhile{script: "true"}, full, root, &during}, runner.LoadConfig(), root, disk, &own)

	if m, ok := full.LastGreen(root); !older || during || !saved || ok {
		t.Errorf("an older map %v, during the listing %v, saved %v, then the map %v (%v); want an older map, none during the listing, a saved record and no map", older, during, saved, m, ok)
	}
}
