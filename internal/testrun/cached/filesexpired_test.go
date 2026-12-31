package cached

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cachedir"
)

// aged sets the clock of each map file of the store back by age, as if its map
// had been saved then.
func aged(t *testing.T, store Files, age time.Duration) {
	t.Helper()
	for _, pattern := range []string{"map-*.json", "proven-*.json"} {
		path, err := cachedir.Path(store.shared(""), pattern)
		if err != nil {
			t.Fatal(err)
		}
		files, _ := filepath.Glob(path)
		if len(files) == 0 {
			t.Fatalf("no file %s", pattern)
		}
		saved := time.Now().Add(-age)
		for _, f := range files {
			if err := os.Chtimes(f, saved, saved); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// indexed are the hashes of the trees that index lists, newest first.
func indexed(store Files, index string) (hs []string) {
	idx, _ := cachedir.Read[[]entry](store.shared(""), index)
	for _, e := range idx {
		hs = append(hs, e.Files["calc.go"])
	}
	return hs
}

// wantMaps checks that both indexes list the trees hs, and that there is a
// file for each of files maps.
func wantMaps(t *testing.T, store Files, files int, hs ...string) {
	t.Helper()
	kept, proven := indexed(store, "maps.json"), indexed(store, "proven-maps.json")
	if !slices.Equal(kept, hs) || !slices.Equal(proven, hs) {
		t.Errorf("kept maps %q and proven maps %q, want %q for both", kept, proven, hs)
	}
	if got := mapFiles(t); got != files {
		t.Errorf("%d files of maps, want %d", got, files)
	}
}

// A save removes the maps that another clone saved longer ago than the age
// limit of the outcome store, with their files. The clone's own maps have no
// limit (#2082).
func TestASaveRemovesTheExpiredMapsOfAnotherClone(t *testing.T) {
	store, a, b := clones(t)
	savedBy(t, store, a, "a")
	savedBy(t, store, b, "b")
	aged(t, store, 121*time.Hour)

	savedBy(t, store, b, "c")

	wantMaps(t, store, 4, "c", "b")
}

// A map of another clone within the limit stays (#2082).
func TestASaveKeepsTheMapsOfAnotherCloneWithinTheLimit(t *testing.T) {
	store, a, b := clones(t)
	savedBy(t, store, a, "a")
	aged(t, store, 119*time.Hour)

	savedBy(t, store, b, "b")

	wantMaps(t, store, 4, "b", "a")
}

// A save that ends between the removal of a map and the write of the index
// leaves an entry without a file. The next save of another clone removes it
// (#2082).
func TestASaveRemovesAnEntryWithoutAFile(t *testing.T) {
	store, a, b := clones(t)
	savedBy(t, store, a, "a")
	for _, index := range []string{"maps.json", "proven-maps.json"} {
		idx, _ := cachedir.Read[[]entry](store.shared(""), index)
		cachedir.Remove(store.shared(""), idx[0].File)
	}

	savedBy(t, store, b, "b")

	wantMaps(t, store, 2, "b")
}

// Without the lock of the store a save removes no expired map (#2082).
func TestASaveWithoutTheLockRemovesNoExpiredMap(t *testing.T) {
	store, a, b := clones(t)
	savedBy(t, store, a, "a")
	aged(t, store, 121*time.Hour)
	lock, err := cachedir.Path(store.shared(""), "maps.lock")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(lock); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join("gone", "lock"), lock); err != nil { // cannot be opened or made
		t.Fatal(err)
	}

	if store.Save(b, treeOf("b")) == nil || store.SaveProven(b, treeOf("b")) == nil {
		t.Error("a map was saved without the lock")
	}

	wantMaps(t, store, 2, "a")
}
