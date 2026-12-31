package toy

import (
	"testing"

	"github.com/s0enke/todd/internal/lang/langtest"
)

// readsContractScenarios are the catalogue's scenarios with a reads fact
// (#2197).
var readsContractScenarios = []string{"reach/mutant-reads-a-data-file", "reach/mutant-reads-another-file"}

// Each contract row of the reads facts gives toy the step's after and facts.
func TestContractReads(t *testing.T) {
	rows, err := langtest.Rows("toy", readsContractScenarios)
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
