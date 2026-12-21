package cachedir

import (
	"maps"
	"os"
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
	path, err := File(root, "killers.json")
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
