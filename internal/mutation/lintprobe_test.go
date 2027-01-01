package mutation

import (
	"testing"

	"github.com/s0enke/todd/internal/runner"
)

// A probe for the lint run of #1873, removed in the next commit: a new call
// of LogLine fails the lint.
func TestLintProbe(t *testing.T) {
	runner.Exec{}.LogLine("probe")
}
