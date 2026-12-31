package cached

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/cachedir"
)

// The latest map is the one saved last, also when the index lists another
// first and when the nearest is another (#2080).
func TestTheLatestMapIsTheOneSavedLast(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: UserCacheDir ignores XDG_CACHE_HOME
	root := t.TempDir()
	a, b := treeOf("a"), treeOf("b")
	if err := saves(root, a, b); err != nil {
		t.Fatal(err)
	}
	idx, _ := cachedir.Read[[]entry](root, "maps.json")
	if len(idx) != 2 {
		t.Fatalf("%d entries, want 2", len(idx))
	}
	if err := cachedir.Write(root, "maps.json", []entry{idx[1], idx[0]}); err != nil {
		t.Fatal(err)
	}
	if got := test((Files{}).Latest(root)); got != "Testb" {
		t.Errorf("latest %q, want Testb", got)
	}
	if got := test((Files{}).Nearest(root, a.Tree)); got != "Testa" {
		t.Errorf("nearest %q, want Testa", got)
	}
}

// Each entry of both indexes names the clone that saved it, by its absolute
// path (#2080).
func TestAnEntryNamesItsClone(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: UserCacheDir ignores XDG_CACHE_HOME
	t.Chdir(t.TempDir())
	clone, err := filepath.Abs(".")
	if err != nil {
		t.Fatal(err)
	}
	if err := (Files{}).Save(".", treeOf("a")); err != nil {
		t.Fatal(err)
	}
	if err := (Files{}).SaveProven(".", treeOf("a")); err != nil {
		t.Fatal(err)
	}
	for _, index := range []string{"maps.json", "proven-maps.json"} {
		idx, _ := cachedir.Read[[]map[string]any](".", index)
		if len(idx) != 1 || idx[0]["Clone"] != clone {
			t.Errorf("%s: %v, want one entry of the clone %s", index, idx, clone)
		}
	}
}

// The indexes of an older version name no clone, and its store has no pointer
// to the latest map: that is the first entry (#2080).
func TestTheIndexesOfAnOlderVersionAreRead(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: UserCacheDir ignores XDG_CACHE_HOME
	root := t.TempDir()
	a, b := treeOf("a"), treeOf("b")
	type older struct {
		File  string
		Files map[string]string
	}
	idx := []older{{"map-b.json", b.Tree.Files}, {"map-a.json", a.Tree.Files}}
	for name, v := range map[string]any{"map-a.json": a, "map-b.json": b, "maps.json": idx, "proven-maps.json": idx} {
		if err := cachedir.Write(root, name, v); err != nil {
			t.Fatal(err)
		}
	}
	latest, nearest, of := test((Files{}).Latest(root)), test((Files{}).Nearest(root, a.Tree)), test((Files{}).Of(root, a.Tree))
	if proven := (Files{}).Proven(root); latest != "Testb" || nearest != "Testa" || of != "Testa" || len(proven) != 2 {
		t.Errorf("latest %q, nearest %q, of the tree %q, %d proven maps; want Testb, Testa, Testa and 2", latest, nearest, of, len(proven))
	}
}
