package result

import (
	"os"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/runwire"
)

// Without a map every test is affected, and nothing is compared: todd does
// not ask for the bindings, so a missing answer is no problem here (#2232).
func TestAffectedUnitsWithoutAMapAskNoBindings(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home) // the user cache's root on macOS
	t.Setenv("XDG_CACHE_HOME", home)

	units, problem := unitsAffected(runwire.Kept, git.Adapter{}, unanswered{pinned{toolchain: "ours", log: os.DevNull}}, config(), t.TempDir(), t.TempDir())

	if units != nil || problem != "" {
		t.Errorf("got %v, problem %q; want nil for every test and no problem", units, problem)
	}
}
