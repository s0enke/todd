package toy

import (
	"testing"

	"github.com/s0enke/todd/internal/lang/langtest"
)

// callsContractScenarios are the catalogue's scenarios with a calls fact
// (#2069).
var callsContractScenarios = []string{"reach/linked-package-changes"}

// Each contract row of the calls facts gives toy the step's after and facts.
func TestContractCalls(t *testing.T) {
	rows, err := langtest.Rows("toy", callsContractScenarios)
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
