package cachedir

import (
	"maps"
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// The killers are kept per project root, like the cache (#230). Before any
// save there are none, in a map the check can add to.
func TestSaveLoadKillers(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: ~/Library/Caches
	root := t.TempDir()
	if got := LoadKillers(root); got == nil || len(got) != 0 {
		t.Fatalf("before any save: got %v (nil: %v), want an empty map", got, got == nil)
	}
	want := map[string]lang.UnitID{"m1": {"calc", "TestAdd"}, "m2": {"calc/sub", "TestSub"}}
	if err := SaveKillers(root, want); err != nil {
		t.Fatal(err)
	}
	if got := LoadKillers(root); !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// A killers store that does not read is no store: no killers, in a map the
// check can add to (#375).
func TestLoadKillersCorrupt(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: ~/Library/Caches
	root := t.TempDir()
	if err := SaveKillers(root, map[string]lang.UnitID{"m1": {"calc", "TestAdd"}}); err != nil {
		t.Fatal(err)
	}
	path, err := Path(root, "killers.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{corrupt"), 0o644); err != nil {
		t.Fatal(err)
	}

	if got := LoadKillers(root); got == nil || len(got) != 0 {
		t.Errorf("got %v (nil: %v), want an empty map", got, got == nil)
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

	if err := SaveKillers(root, map[string]lang.UnitID{}); err != nil {
		t.Fatal(err)
	}

	path, err := Path(root, "killers.json")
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
