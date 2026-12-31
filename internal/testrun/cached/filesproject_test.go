package cached

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/covermap"
)

// clones are the store of one project in a new cache dir, and the roots of two
// clones of it (#2081).
func clones(t *testing.T) (store Files, a, b string) {
	t.Helper()
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: UserCacheDir ignores XDG_CACHE_HOME
	return Files{Project: "roots:"}, t.TempDir(), t.TempDir()
}

// savedBy saves the maps of the trees hs in the clone at root, as kept and as
// proven maps.
func savedBy(t *testing.T, store Files, root string, hs ...string) {
	t.Helper()
	for _, h := range hs {
		if err := errors.Join(store.Save(root, treeOf(h)), store.SaveProven(root, treeOf(h))); err != nil {
			t.Fatal(err)
		}
	}
}

// mapFiles is how many files of maps, kept and proven, the cache dir has.
func mapFiles(t *testing.T) int {
	t.Helper()
	dir, err := os.UserCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	kept, _ := filepath.Glob(filepath.Join(dir, "todd", "*", "map-*.json"))
	proven, _ := filepath.Glob(filepath.Join(dir, "todd", "*", "proven-?*[0-9a-f].json"))
	return len(kept) + len(proven)
}

// A clone finds the map that another clone saved, and its latest map is its
// own (#2081).
func TestTheClonesOfAProjectShareTheirMaps(t *testing.T) {
	store, a, b := clones(t)
	savedBy(t, store, a, "a")
	savedBy(t, store, b, "b")

	tree := treeOf("a").Tree
	if nearest, of := test(store.Nearest(b, tree)), test(store.Of(b, tree)); nearest != "Testa" || of != "Testa" {
		t.Errorf("nearest %q, of the tree %q in the other clone; want Testa for both", nearest, of)
	}
	if proven := store.Proven(b); len(proven) != 2 {
		t.Errorf("%d proven maps, want the 2 of both clones", len(proven))
	}
	if inA, inB, inNew := test(store.Latest(a)), test(store.Latest(b)), test(store.Latest(t.TempDir())); inA != "Testa" || inB != "Testb" || inNew != "" {
		t.Errorf("latest %q, %q and %q in a new clone; want Testa, Testb and none", inA, inB, inNew)
	}
}

// A save that cannot tell its clone keeps no map: every clone would take it
// for its own (#2081).
func TestASaveWithoutAWorkingDirKeepsNoSharedMap(t *testing.T) {
	store, a, _ := clones(t)
	gone := filepath.Join(t.TempDir(), "gone")
	if err := os.Mkdir(gone, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(gone)
	if err := os.Remove(gone); err != nil {
		t.Fatal(err)
	}

	if store.Save(".", treeOf("a")) == nil || store.SaveProven(".", treeOf("a")) == nil {
		t.Error("a save without a working dir gives no error")
	}
	if _, ok := store.Nearest(a, treeOf("a").Tree); ok || len(store.Proven(a)) != 0 || mapFiles(t) != 0 {
		t.Error("a map of no clone is in the shared folder")
	}
}

// Another project and a root without a project see none of the maps (#2081).
func TestAnotherProjectSeesNoMapOfTheClones(t *testing.T) {
	store, a, _ := clones(t)
	savedBy(t, store, a, "a")
	for _, other := range []Files{{Project: "others:"}, {}} {
		if _, ok := other.Nearest(a, treeOf("a").Tree); ok || len(other.Proven(a)) != 0 {
			t.Errorf("the project %q sees a map, want none", other.Project)
		}
	}
}

// Each clone keeps its own three newest maps of each kind: the saves of
// another one remove none of them, also not for the same tree (#2081).
func TestEachCloneKeepsItsOwnThreeMaps(t *testing.T) {
	store, a, b := clones(t)
	savedBy(t, store, a, "a", "b", "c", "d")
	savedBy(t, store, b, "d", "e", "f", "g", "h")

	for h, want := range map[string]string{"a": "", "b": "Testb", "c": "Testc", "d": "Testd", "e": "", "f": "Testf", "g": "Testg", "h": "Testh"} {
		if got := test(store.Of(b, treeOf(h).Tree)); got != want {
			t.Errorf("the map of the tree %s is %q, want %q", h, got, want)
		}
	}
	if latest := test(store.Latest(a)); latest != "Testd" {
		t.Errorf("latest %q in the first clone, want Testd", latest)
	}
	if proven, files := len(store.Proven(a)), mapFiles(t); proven != 6 || files != 12 {
		t.Errorf("%d proven maps and %d files of maps, want 6 and 12", proven, files)
	}
}

// A save removes the maps of a clone whose folder is gone, such as the copy
// that a checkpoint checks, with their files (#2081).
func TestASaveRemovesTheMapsOfAGoneClone(t *testing.T) {
	store, a, b := clones(t)
	savedBy(t, store, a, "a", "b")
	if err := os.Remove(a); err != nil {
		t.Fatal(err)
	}
	if got := test(store.Nearest(b, treeOf("a").Tree)); got != "Testa" {
		t.Errorf("nearest %q before the save, want Testa", got)
	}

	savedBy(t, store, b, "c")

	if got := test(store.Nearest(b, treeOf("a").Tree)); got != "Testc" {
		t.Errorf("nearest %q after the save, want Testc", got)
	}
	if proven, files := len(store.Proven(b)), mapFiles(t); proven != 1 || files != 2 {
		t.Errorf("%d proven maps and %d files of maps, want 1 and 2", proven, files)
	}
}

// The drop of a clone's cache leaves the maps of the project, and takes the
// name of its latest one (#2081).
func TestTheDropOfACloneLeavesTheSharedMaps(t *testing.T) {
	store, a, b := clones(t)
	savedBy(t, store, a, "a")

	cachedir.Drop(a)

	if nearest, proven := test(store.Nearest(b, treeOf("a").Tree)), len(store.Proven(b)); nearest != "Testa" || proven != 1 {
		t.Errorf("nearest %q and %d proven maps after the drop, want Testa and 1", nearest, proven)
	}
	if _, ok := store.Latest(a); ok {
		t.Error("the dropped clone has a latest map, want none")
	}
}

// A map that another clone made in another environment is not the nearest:
// it leaves every unit stale. The own one is, as without other clones (#2081).
func TestNearestSkipsAnotherEnvironmentOfAnotherClone(t *testing.T) {
	store, a, b := clones(t)
	in := func(h, environment string) covermap.Taken {
		c := treeOf(h)
		c.Tree.Environment = environment
		return c
	}
	if err := store.Save(a, in("a", "go1")); err != nil {
		t.Fatal(err)
	}
	now := in("a", "go2").Tree
	if got := test(store.Nearest(b, now)); got != "" {
		t.Errorf("nearest %q of another environment, want none", got)
	}
	if got := test(store.Nearest(a, now)); got != "Testa" {
		t.Errorf("nearest %q in the clone that saved it, want Testa", got)
	}
	if err := store.Save(b, in("b", "go2")); err != nil {
		t.Fatal(err)
	}
	if got := test(store.Nearest(b, now)); got != "Testb" {
		t.Errorf("nearest %q, want Testb", got)
	}
	if got := test(store.Nearest(b, in("a", "go1").Tree)); got != "Testa" {
		t.Errorf("nearest %q in the environment of the other clone, want Testa", got)
	}
}

// The maps of an older version, which names no clone, are the root's own: a
// save keeps them up to three (#2081).
func TestASaveKeepsTheMapsOfAnOlderVersion(t *testing.T) {
	clones(t)
	root, older := t.TempDir(), treeOf("a")
	if err := errors.Join(
		cachedir.Write(root, "map-a.json", older),
		cachedir.Write(root, "maps.json", []entry{{File: "map-a.json", Files: older.Tree.Files}}),
	); err != nil {
		t.Fatal(err)
	}

	if err := saves(root, treeOf("b"), treeOf("c")); err != nil {
		t.Fatal(err)
	}
	if got := test((Files{}).Of(root, older.Tree)); got != "Testa" {
		t.Errorf("the older map is %q, want Testa", got)
	}
	if err := saves(root, treeOf("d")); err != nil {
		t.Fatal(err)
	}
	if got := test((Files{}).Of(root, older.Tree)); got != "" {
		t.Errorf("the older map is %q beyond three, want none", got)
	}
}
