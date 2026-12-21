package cached

import (
	"testing"

	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// The contract of a map store: the one in files and the one in memory
// answer alike, so a unit test on the fake says what Files does.
func TestMapStoresAnswerAlike(t *testing.T) {
	for name, s := range map[string]testrun.KeptMaps{"files": Files{}, "memory": &testruntest.KeptMaps{}} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			testruntest.KeptMapsContract(t, s)
		})
	}
}
