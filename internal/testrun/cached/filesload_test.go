package cached

import (
	"os"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
)

// savedCalc is the map that the store's tests save: calc.go with Add (lines
// 3-5) and Sub (lines 7-9), and a test for each, which ran it.
func savedCalc() covermap.Taken {
	return covermap.Taken{
		Tree: covermap.Tree{
			Files: map[string]string{"calc.go": "h1", "README": "r1"},
			Shapes: map[string]lang.Shape{"calc.go": {Funcs: map[string]lang.Func{
				"Add": {Body: "add1", From: 3, To: 5}, "Sub": {Body: "sub1", From: 7, To: 9},
			}}},
		},
		Map: lang.CoverageMap{Units: []lang.Unit{
			{Package: "calc", Test: "TestAdd", Ran: []lang.Block{{File: "calc.go", From: 4, To: 4}}},
			{Package: "calc", Test: "TestSub", Ran: []lang.Block{{File: "calc.go", From: 8, To: 8}}},
		}},
	}
}

// The cache lives in the user's cache dir, one per project root.
func TestSaveLoad(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: ~/Library/Caches
	a, b := t.TempDir(), t.TempDir()
	if _, ok := (Files{}).Latest(a); ok {
		t.Fatal("cache before any save")
	}
	if err := (Files{}).Save(a, savedCalc()); err != nil {
		t.Fatal(err)
	}
	got, ok := (Files{}).Latest(a)
	if !ok || !reflect.DeepEqual(got, savedCalc()) {
		t.Errorf("loaded %+v (ok %v), want what was saved", got, ok)
	}
	if _, ok := (Files{}).Latest(b); ok {
		t.Error("another project's root sees the cache")
	}
}

// A relative root is the project it names from the working dir: "." in two
// projects is two caches (#306).
func TestSaveLoadRelativeRoot(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: ~/Library/Caches
	a, b := t.TempDir(), t.TempDir()
	t.Chdir(a)
	if err := (Files{}).Save(".", savedCalc()); err != nil {
		t.Fatal(err)
	}
	if _, ok := (Files{}).Latest(a); !ok {
		t.Error(`the project's absolute root does not see the cache saved as "."`)
	}
	t.Chdir(b)
	if _, ok := (Files{}).Latest("."); ok {
		t.Error(`another project's "." sees the cache`)
	}
}

// Without a user cache dir there is nowhere to keep the cache: saving fails
// and writes nothing, never into the project.
func TestSaveWithoutCacheDir(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", "")
	t.Setenv("HOME", "")
	dir := t.TempDir()
	t.Chdir(dir)

	if err := (Files{}).Save(".", savedCalc()); err == nil {
		t.Error("saved without a cache dir")
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Errorf("wrote %v into the project", entries)
	}
}
