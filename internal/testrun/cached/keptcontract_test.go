package cached

import (
	"testing"

	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// The file store gives each row of the contract its answers (#1726).
func TestFilesContract(t *testing.T) {
	store := func(project string) testrun.KeptMaps { return Files{Project: project} }
	for _, r := range testruntest.KeptRows {
		t.Run(r.Name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("HOME", t.TempDir()) // macOS: UserCacheDir ignores XDG
			if err := r.CheckNew(store, t.TempDir(), t.TempDir()); err != nil {
				t.Error(err)
			}
		})
	}
}
