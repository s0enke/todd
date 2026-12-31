package cached

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/s0enke/todd/internal/cachedir"
)

// Two checks that save and two that read at once: each index names as many
// maps as there are files, and no reader misses a map that an index names
// (#2080).
func TestTwoChecksUseTheKeptMapsAtOnce(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: UserCacheDir ignores XDG_CACHE_HOME
	root := t.TempDir()
	save := func(h string) error {
		return errors.Join((Files{}).Save(root, treeOf(h)), (Files{}).SaveProven(root, treeOf(h)))
	}
	for i := range keptMaps {
		if err := save(fmt.Sprint("before", i)); err != nil {
			t.Fatal(err)
		}
	}

	var writers, readers sync.WaitGroup
	var saved atomic.Bool
	for w := range 2 {
		writers.Go(func() {
			for i := range 30 {
				if err := save(fmt.Sprint("writer", w, "tree", i)); err != nil {
					t.Error(err)
				}
			}
		})
		readers.Go(func() {
			for there := true; there && !saved.Load(); {
				there = allThere(t, root)
			}
		})
	}
	writers.Wait()
	saved.Store(true)
	readers.Wait()

	filesAsNamed(t, root, "maps.json", "map-*.json")
	filesAsNamed(t, root, "proven-maps.json", "proven-?*[0-9a-f].json")
}

// allThere says whether a reader gets a map of each kind that the indexes of
// root name.
func allThere(t *testing.T, root string) bool {
	_, nearest := (Files{}).Nearest(root, treeOf("none").Tree)
	_, latest := (Files{}).Latest(root)
	proven := len((Files{}).Proven(root))
	there := nearest && latest && proven == keptMaps
	if !there {
		t.Errorf("nearest there %v, latest there %v, %d proven maps; want each and %d", nearest, latest, proven, keptMaps)
	}
	return there
}

// filesAsNamed checks that index names keptMaps maps, each with its file, and
// that pattern finds no other.
func filesAsNamed(t *testing.T, root, index, pattern string) {
	path, err := cachedir.Path(root, pattern)
	if err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob(path)
	idx, _ := cachedir.Read[[]entry](root, index)
	named := 0
	for _, e := range idx {
		path, _ := cachedir.Path(root, e.File)
		if _, err := os.Stat(path); err == nil {
			named++
		}
	}
	if len(files) != keptMaps || len(idx) != keptMaps || named != keptMaps {
		t.Errorf("%s: %d map files, %d entries, %d of them with a file; want %d each", index, len(files), len(idx), named, keptMaps)
	}
}

// Without its lock the store has no map to give and keeps none, which costs a
// map run; what it had is there again with the lock (#2080).
func TestAStoreWithoutItsLockHasNoMap(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: UserCacheDir ignores XDG_CACHE_HOME
	root := t.TempDir()
	a, b := treeOf("a"), treeOf("b")
	if err := errors.Join((Files{}).Save(root, a), (Files{}).SaveProven(root, a)); err != nil {
		t.Fatal(err)
	}
	lock, err := cachedir.Path(root, "maps.lock")
	if err != nil {
		t.Fatal(err)
	}
	_ = os.Remove(lock)
	if err := os.Symlink(filepath.Join("gone", "lock"), lock); err != nil { // cannot be opened or made, by root neither
		t.Fatal(err)
	}

	_, latest := (Files{}).Latest(root)
	_, nearest := (Files{}).Nearest(root, a.Tree)
	_, of := (Files{}).Of(root, a.Tree)
	if proven := (Files{}).Proven(root); latest || nearest || of || len(proven) != 0 {
		t.Errorf("latest there %v, nearest there %v, of the tree there %v, %d proven maps; want none", latest, nearest, of, len(proven))
	}
	if (Files{}).Save(root, b) == nil || (Files{}).SaveProven(root, b) == nil {
		t.Error("a map was saved without the lock")
	}

	if err := os.Remove(lock); err != nil {
		t.Fatal(err)
	}
	if got := test((Files{}).Latest(root)); got != "Testa" {
		t.Errorf("latest %q with the lock again, want Testa", got)
	}
	if proven := (Files{}).Proven(root); len(proven) != 1 || test(proven[0], true) != "Testa" {
		t.Errorf("proven maps %v with the lock again, want the one of Testa", proven)
	}
}
