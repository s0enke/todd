package cached

import (
	"testing"

	"github.com/s0enke/todd/internal/covermap"
)

// nearStore is a store of kept whose nearest proven map to a tree is named
// after the environment of the tree.
type nearStore struct{ sizedMaps }

func (nearStore) NearestProven(root string, now covermap.Tree) []covermap.Taken {
	return []covermap.Taken{sized{name: root + now.Environment, units: 1}.cache()}
}

// The refresh reads the proven maps nearest to the tree of now, as those of a
// project can be many (#2081).
func TestRefreshBaseReadsTheNearestProvenMaps(t *testing.T) {
	store := nearStore{sizedMaps{kept: &sized{"kept", 4, 2, false}, proven: []sized{{"newest", 4, 1, false}}}}
	staleOf := func(from covermap.Taken) leftStale {
		if from.Map.Units[0].Test == "/rootnow0" {
			return leftStale{}
		}
		return store.staleOf(from)
	}

	from, _ := refreshStart(store, lined(func(string, ...any) {}), "/root", covermap.Tree{Environment: "now"}, staleOf)

	if got := from.Map.Units[0].Test; got != "/rootnow0" {
		t.Errorf("started from the map of %s, want the nearest proven map of /root to now", got)
	}
}
