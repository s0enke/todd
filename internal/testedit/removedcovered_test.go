package testedit

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A test file deleted (Removed) covers the whole package, with no problem:
// Go's TestFileEdit cannot read the marker (#1222).
func TestCoveredRemoved(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module m\n\ngo 1.22\n",
		"calc.go":      "package m\n\nfunc Add(a, b int) int { return a + b }\n",
		"calc_test.go": "package m\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fail()\n\t}\n}\n",
	})

	funcs, problem := Covered(runwire.Broker, git.Adapter{}, golang.Go{}, runner.LoadConfig(), root, ".", "calc_test.go", runner.Removed)

	if funcs != nil || problem != "" {
		t.Errorf("got %v, problem %q; want nil (the whole package), no problem", funcs, problem)
	}
}
