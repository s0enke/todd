package toy

import (
	"testing"

	"github.com/s0enke/todd/internal/lang/langtest"
)

// provenContractScenarios are the catalogue's scenarios of the proven maps
// (#1770).
var provenContractScenarios = []string{"proven/call-the-map-cannot-see", "proven/run-breaks-off", "proven/denied-then-different"}

// Each contract row of the proven maps gives toy the step's after.
func TestContractProven(t *testing.T) {
	rows, err := langtest.Rows("toy", provenContractScenarios)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		t.Run(r.Name, func(t *testing.T) {
			t.Parallel()
			if err := r.Check(Toy{}, t.TempDir(), nil); err != nil {
				t.Error(err)
			}
		})
	}
}
