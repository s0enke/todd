package cached

import (
	"errors"
	"testing"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/savedby"
)

// The nearest maps of an index that names no clone, as an older version wrote
// it, do not say whose they are (#2084). The own ones and those of another
// clone are rows of testruntest.KeptRows.
func TestAMapWithoutACloneIsOfNoKnownClone(t *testing.T) {
	clones(t)
	root, older := t.TempDir(), treeOf("a")
	index := []entry{{File: "map-a.json", Files: older.Tree.Files}}
	if err := errors.Join(
		cachedir.Write(root, "map-a.json", older),
		cachedir.Write(root, "maps.json", index),
		cachedir.Write(root, "proven-maps.json", index),
	); err != nil {
		t.Fatal(err)
	}

	nearest, ok := (Files{}).Nearest(root, older.Tree)
	proven := (Files{}).NearestProven(root, older.Tree)

	if !ok || len(proven) != 1 || nearest.SavedBy != savedby.Unknown || proven[0].SavedBy != savedby.Unknown {
		t.Errorf("nearest %v, %v and proven %v, want one of each of no known clone", nearest.SavedBy, ok, proven)
	}
}

// The nearest maps say whether the clone that asks saved them (#2084).
func TestTheNearestMapsSayWhoseTheyAre(t *testing.T) {
	store, a, b := clones(t)
	savedBy(t, store, a, "a")
	savedBy(t, store, b, "b")

	for _, tc := range []struct {
		tree string
		want savedby.Clone
	}{{"a", savedby.Own}, {"b", savedby.Other}} {
		nearest, _ := store.Nearest(a, treeOf(tc.tree).Tree)
		if nearest.SavedBy != tc.want {
			t.Errorf("the nearest map of the tree %s is of %v, want %v", tc.tree, nearest.SavedBy, tc.want)
		}
	}
	proven := store.NearestProven(a, treeOf("a").Tree) // newest first
	if len(proven) != 2 || proven[0].SavedBy != savedby.Other || proven[1].SavedBy != savedby.Own {
		t.Errorf("proven maps %v, want the other clone's and then its own", proven)
	}
}
