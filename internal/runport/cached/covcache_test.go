package cached

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
)

// The cache lives in the user's cache dir, one per project root.
func TestSaveLoad(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: ~/Library/Caches
	a, b := t.TempDir(), t.TempDir()
	if _, ok := Load(a); ok {
		t.Fatal("cache before any save")
	}
	if err := Save(a, savedCalc()); err != nil {
		t.Fatal(err)
	}
	got, ok := Load(a)
	if !ok || !slices.EqualFunc(got.Map.Units, savedCalc().Map.Units, func(x, y lang.Unit) bool { return x.Test == y.Test && slices.Equal(x.Ran, y.Ran) }) ||
		got.Tree.Shapes["calc.go"].Funcs["Sub"] != savedCalc().Tree.Shapes["calc.go"].Funcs["Sub"] || got.Tree.Files["README"] != "r1" {
		t.Errorf("loaded %+v (ok %v), want what was saved", got, ok)
	}
	if _, ok := Load(b); ok {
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
	if err := Save(".", savedCalc()); err != nil {
		t.Fatal(err)
	}
	if _, ok := Load(a); !ok {
		t.Error(`the project's absolute root does not see the cache saved as "."`)
	}
	t.Chdir(b)
	if _, ok := Load("."); ok {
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

	if err := Save(".", savedCalc()); err == nil {
		t.Error("saved without a cache dir")
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Errorf("wrote %v into the project", entries)
	}
}

// The cache dir is made with mode 0755, before the umask: the user writes
// it, others may read it (#442).
func TestSaveCacheDirMode(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: ~/Library/Caches
	root := t.TempDir()
	want := filepath.Join(t.TempDir(), "want")
	if err := os.Mkdir(want, 0o755); err != nil {
		t.Fatal(err)
	}

	if err := cachedir.SaveKillers(root, map[string]lang.UnitID{}); err != nil {
		t.Fatal(err)
	}

	path, err := cachedir.File(root, "killers.json")
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.Stat(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	if w, _ := os.Stat(want); got.Mode() != w.Mode() {
		t.Errorf("cache dir mode %v, want %v", got.Mode(), w.Mode())
	}
}

// savedCalc is the kept map the store's tests save: their own copy.
func savedCalc() covermap.Cache {
	return covermap.Cache{
		Tree: covermap.Tree{
			Files: map[string]string{"calc.go": "h1", "calc_test.go": "t1", "README": "r1", "sub/sub_test.go": "u1"},
			Shapes: map[string]lang.Shape{"calc.go": {Skeleton: "s1", Funcs: map[string]lang.Func{
				"Add": {Body: "add1", From: 3, To: 5},
				"Sub": {Body: "sub1", From: 7, To: 9},
			}}},
			Tests: map[string]covermap.TestFile{"calc_test.go": {NonTests: "n1", Tests: map[string]string{"TestAdd": "ta1", "TestSub": "ts1"}}},
		},
		Map: lang.CoverageMap{Units: []lang.Unit{
			{Package: "calc", Test: "TestAdd", Ran: []lang.Block{{File: "calc.go", From: 4, To: 4}}},
			{Package: "calc", Test: "TestSub", Ran: []lang.Block{{File: "calc.go", From: 8, To: 8}}},
		}, Packages: map[string]string{"calc": ".", "calc/sub": "sub"}},
	}
}
