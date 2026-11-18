// Package contract holds the Go adapter's contract rows (Q100): each
// catalogue step's tree through go test -json and Parse, compared with
// the step's after. They live outside golang so that golang's mutants meet
// only its fast unit tests first, and real go test runs only for the
// mutants those miss.
package contract

import (
	"testing"

	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/lang/langtest"
)

// contractScenarios are the catalogue scenarios whose test results after
// each step Go's contract rows check (Q100).
var contractScenarios = []string{"tampering/delete-check", "amber/broken-test-edit", "amber/fix-step-by-step", "amber/pass-through", "amber/skip-red", "red/breaks-passing-test", "red/change-test-first", "red/committed-red-stays-red", "red/delete-passing-test", "red/delete-redundant-test", "red/fix-red-test", "red/passing-test-message", "red/rename-passing-test", "red/weaken-passing-test"}

// Each contract row's tree gives Go the step's after. GOFLAGS is cleared:
// the coverage map sets -cover for the tests' own builds, never for the
// tools a row runs (#166).
func TestContract(t *testing.T) {
	rows, err := langtest.Rows("go", contractScenarios)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		t.Run(r.Name, func(t *testing.T) {
			t.Parallel()
			if err := r.Check(golang.Go{}, t.TempDir(), []string{"GOFLAGS="}); err != nil {
				t.Error(err)
			}
		})
	}
}
