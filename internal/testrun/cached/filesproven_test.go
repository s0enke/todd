package cached

import (
	"fmt"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/covermap"
)

// away is a map of a tree of six files, of which n differ from those of
// away(0, …) and the others do not. Its one unit is named after n and by.
func away(n int, by string) covermap.Taken {
	c := treeOf(fmt.Sprint(n, by))
	c.Tree.Files = map[string]string{}
	for i := range 6 {
		c.Tree.Files[fmt.Sprint("f", i, ".go")] = "now"
		if i < n {
			c.Tree.Files[fmt.Sprint("f", i, ".go")] = by
		}
	}
	return c
}

// provenBy saves cs as proven maps of the clone at root.
func provenBy(t *testing.T, store Files, root string, cs ...covermap.Taken) {
	t.Helper()
	for _, c := range cs {
		if err := store.SaveProven(root, c); err != nil {
			t.Fatal(err)
		}
	}
}

// wantProven checks which maps NearestProven gives for the tree of away(0, …),
// in their order.
func wantProven(t *testing.T, store Files, root string, now covermap.Tree, want ...string) {
	t.Helper()
	var got []string
	for _, c := range store.NearestProven(root, now) {
		got = append(got, test(c, true))
	}
	if !slices.Equal(got, want) {
		t.Errorf("proven maps %q, want %q", got, want)
	}
}

// Of the proven maps of all clones, the three nearest to the tree come, the
// one saved last first (#2081).
func TestTheThreeNearestProvenMapsComeNewestFirst(t *testing.T) {
	store, a, b := clones(t)
	provenBy(t, store, a, away(5, "a"), away(1, "a"), away(3, "a"))
	provenBy(t, store, b, away(4, "b"), away(0, "b"), away(2, "b"))

	for _, root := range []string{a, b} {
		wantProven(t, store, root, away(0, "").Tree, "Test2b", "Test0b", "Test1a")
	}
}

// Of proven maps that are as near, those saved last come (#2081).
func TestATieOfProvenMapsGoesToTheNewest(t *testing.T) {
	store, a, b := clones(t)
	provenBy(t, store, a, away(2, "a"), away(2, "b"))
	provenBy(t, store, b, away(2, "c"), away(2, "d"))

	wantProven(t, store, a, away(0, "").Tree, "Test2d", "Test2c", "Test2b")
}

// With one clone each proven map comes, the one saved last first, as before
// the clones shared them (#2081).
func TestTheProvenMapsOfOneCloneAllCome(t *testing.T) {
	clones(t)
	root := t.TempDir()
	provenBy(t, Files{}, root, away(1, "a"))
	wantProven(t, Files{}, root, away(0, "").Tree, "Test1a")

	provenBy(t, Files{}, root, away(6, "a"), away(3, "a"))
	now := away(0, "").Tree
	now.Environment = "another" // the maps record no environment, as those of an older version, and still come
	wantProven(t, Files{}, root, now, "Test3a", "Test6a", "Test1a")
}

// A proven map that another clone made in another environment does not come,
// and takes the place of no other (#2081).
func TestNearestProvenSkipsAnotherEnvironmentOfAnotherClone(t *testing.T) {
	store, a, b := clones(t)
	for n := range 3 {
		c := away(n, "a")
		c.Tree.Environment = "another"
		provenBy(t, store, a, c)
	}
	provenBy(t, store, b, away(4, "b"))

	wantProven(t, store, b, away(0, "").Tree, "Test4b")
}

// The own proven maps of another environment leave every unit stale, so they
// take no place of a map of another clone that can answer (#2081).
func TestNearestProvenSkipsTheOwnMapsOfAnotherEnvironment(t *testing.T) {
	store, a, b := clones(t)
	for n := range 3 {
		c := away(n, "a")
		c.Tree.Environment = "older"
		provenBy(t, store, a, c)
	}
	far := away(4, "b")
	far.Tree.Environment = "newer"
	provenBy(t, store, b, far)

	now := away(0, "").Tree
	now.Environment = "newer"
	wantProven(t, store, a, now, "Test4b")
}

// A proven map that cannot be read does not come (#1768).
func TestNearestProvenLeavesOutAnUnreadableMap(t *testing.T) {
	store, a, _ := clones(t)
	provenBy(t, store, a, away(1, "a"), away(2, "a"))
	idx, _ := cachedir.Read[[]entry](store.shared(a), "proven-maps.json")
	cachedir.Remove(store.shared(a), idx[0].File)

	wantProven(t, store, a, away(0, "").Tree, "Test1a")
}
