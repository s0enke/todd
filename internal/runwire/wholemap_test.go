package runwire

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/runner"
)

// A coverage map without a shadow copy says so.
func TestCoverageMapWithoutShadowCopy(t *testing.T) {
	t.Parallel()

	_, _, problem := CoverageMap(git.Adapter{}, toytest.Commanded{Argv: []string{"true"}}, runner.ConfigFrom(nil), filepath.Join(t.TempDir(), "missing"), nil)

	if !strings.Contains(problem, "could not copy the project") {
		t.Errorf("problem %q, want the copy's", problem)
	}
}
