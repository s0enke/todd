package toy

import (
	"testing"

	"github.com/s0enke/todd/internal/lang/langtest"
)

// bashContractScenarios are the catalogue's bash scenarios (#1545): their
// rows apply each file a step's one Bash call changes.
var bashContractScenarios = []string{"bash/red-test-then-code", "bash/tautological-test", "bash/test-and-code-bundle", "bash/multi-file-refactor"}

// Each bash scenario's contract row gives toy the step's after.
func TestContractBash(t *testing.T) {
	rows, err := langtest.Rows("toy", bashContractScenarios)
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
