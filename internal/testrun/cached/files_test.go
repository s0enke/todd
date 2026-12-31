package cached

import (
	"errors"
	"os"
	"testing"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// treeOf is a tree of one file with this content hash, and its map: one
// unit named after it.
func treeOf(h string) covermap.Taken {
	return covermap.Taken{Tree: covermap.Tree{Files: map[string]string{"calc.go": h}}, Map: lang.CoverageMap{Units: []lang.Unit{{Package: "p", Test: "Test" + h}}}}
}

// test is the one unit of a map, or "" for none.
func test(c covermap.Taken, ok bool) string {
	if !ok || len(c.Map.Units) != 1 {
		return ""
	}
	return c.Map.Units[0].Test
}

func saves(root string, cs ...covermap.Taken) error {
	for _, c := range cs {
		if err := (Files{}).Save(root, c); err != nil {
			return err
		}
	}
	return nil
}

// The maps of the last trees are kept (#763): Nearest gives the one of the
// tree closest to now, so after a denied edit nothing runs again; Latest
// the one saved last. The oldest goes beyond three; a tree saved again is one map.
// Without an index, the map older versions kept is the only one.
func TestMapSet(t *testing.T) {
	a, b, c, d := treeOf("a"), treeOf("b"), treeOf("c"), treeOf("d")
	ab := treeOf("ab") // a with a file more
	ab.Tree.Files = map[string]string{"calc.go": "a", "new.go": "b"}
	for _, tc := range []struct {
		name          string
		set           func(root string) error
		now           covermap.Tree
		nearest, load string
		maps          int // in the index
	}{
		{"the tree before a deny", func(root string) error { return saves(root, a, b) }, a.Tree, "Testa", "Testb", 2},
		{"beyond three", func(root string) error { return saves(root, a, b, c, d) }, a.Tree, "Testd", "Testd", 3},
		{"a file more than the latest", func(root string) error { return saves(root, ab, a) }, ab.Tree, "Testab", "Testa", 2},
		{"a tree saved again", func(root string) error { return saves(root, a, a) }, a.Tree, "Testa", "Testa", 1},
		{"older versions' map", func(root string) error { return cachedir.Write(root, "coverage-map.json", a) }, b.Tree, "Testa", "Testa", 0},
		{"a broken index", func(root string) error { return cachedir.Write(root, "maps.json", "no index") }, a.Tree, "", "", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := t.TempDir()
			if err := tc.set(root); err != nil {
				t.Fatal(err)
			}

			nearest, ok := (Files{}).Nearest(root, tc.now)
			load := test((Files{}).Latest(root))

			idx, _ := cachedir.Read[[]entry](root, "maps.json")
			if test(nearest, ok) != tc.nearest || load != tc.load || len(idx) != tc.maps {
				t.Errorf("nearest %q, load %q, %d maps; want %q, %q, %d", test(nearest, ok), load, len(idx), tc.nearest, tc.load, tc.maps)
			}
			if stale, all := staleness.StaleThrough(nearest, tc.now, "", nil); tc.nearest == "Testa" && tc.now.Files["calc.go"] == "a" && (all || len(stale) > 0) {
				t.Errorf("stale %v, all %v; want none against its own tree", stale, all)
			}
		})
	}
}

// The oldest map's file goes with it.
func TestMapSetRemovesTheOldest(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := t.TempDir()
	if err := saves(root, treeOf("a"), treeOf("b"), treeOf("c")); err != nil {
		t.Fatal(err)
	}
	idx, _ := cachedir.Read[[]entry](root, "maps.json")
	oldest, _ := cachedir.Path(root, idx[len(idx)-1].File)

	if err := (Files{}).Save(root, treeOf("d")); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(oldest); !os.IsNotExist(err) {
		t.Errorf("the oldest map's file: %v, want gone", err)
	}
}

// A map that cannot be written stays out of the index: Nearest would pick
// a file that is not there.
func TestMapSetLeavesOutAnUnwrittenMap(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := t.TempDir()
	if err := (Files{}).Save(root, treeOf("a")); err != nil {
		t.Fatal(err)
	}
	idx, _ := cachedir.Read[[]entry](root, "maps.json")
	path, _ := cachedir.Path(root, idx[0].File)
	index, _ := cachedir.Path(root, "maps.json")
	if err := errors.Join(os.Remove(path), os.Remove(index), os.Mkdir(path, 0o755)); err != nil {
		t.Fatal(err)
	}

	err := (Files{}).Save(root, treeOf("a"))

	if _, ok := cachedir.Read[[]entry](root, "maps.json"); err == nil || ok {
		t.Errorf("err %v, index written %v; want an error and no index", err, ok)
	}
}
