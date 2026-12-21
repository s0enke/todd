package cached

import (
	"testing"

	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// The map store in files answers the contract of a map store, as the one
// in memory does (testruntest): a unit test on the fake says what Files does.
func TestFilesAnswerTheKeptMapsContract(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	testruntest.KeptMapsContract(t, Files{})
}
