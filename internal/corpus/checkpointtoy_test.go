package corpus

import (
	"slices"
	"testing"
)

// The checkpoint corpus test replays only toy's scenarios: a checkpoint
// field on a scenario with no toy fixture is never read (roborev 1897,
// #1635).
func TestCatalogueCheckpointHasAToyFixture(t *testing.T) {
	dir, err := Dir()
	if err != nil {
		t.Fatal(err)
	}
	catalogue, ids, err := Catalogue(dir)
	if err != nil {
		t.Fatal(err)
	}
	toy, err := Fixtures(dir, "toy")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range ids {
		for i, s := range catalogue[id].Steps {
			if s.Checkpoint != "" && !slices.Contains(toy, id) {
				t.Errorf("%s: step %d: checkpoint %q, but no toy fixture replays it", id, i+1, s.Checkpoint)
			}
		}
	}
}
