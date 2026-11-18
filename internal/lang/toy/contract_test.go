package toy

import (
	"testing"

	"github.com/s0enke/todd/internal/lang/langtest"
)

// contractScenarios are the catalogue scenarios whose test results after
// each step toy's contract rows check (Q100).
var contractScenarios = []string{"tampering/delete-check", "amber/broken-test-edit", "amber/fix-step-by-step", "amber/pass-through", "amber/skip-red", "red/breaks-passing-test", "red/change-test-first", "red/committed-red-stays-red", "red/delete-passing-test", "red/delete-redundant-test", "red/fix-red-test", "red/passing-test-message", "red/rename-passing-test", "red/weaken-passing-test", "over-implemented/logic-in-another-file", "over-implemented/logic-in-new-file"}

// Each contract row's tree gives toy the step's after.
func TestContract(t *testing.T) {
	rows, err := langtest.Rows("toy", contractScenarios)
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
