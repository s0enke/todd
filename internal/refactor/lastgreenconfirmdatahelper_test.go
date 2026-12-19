package refactor

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// confirmedWithChangedData is confirmedWithChangedDataAt with HEAD
// holding the last green's data.txt, 1 (#1589).
func confirmedWithChangedData(t *testing.T, check string) ([]lang.Mutant, string) {
	t.Helper()
	return confirmedWithChangedDataAt(t, "1\n", check)
}
