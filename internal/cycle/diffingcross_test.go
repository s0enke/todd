package cycle

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
)

// crossDiffTool is diffTool whose mutation run runs the tests at path
// "tests" too, as PHP's runs Codeception's suites.
type crossDiffTool struct{ diffTool }

func (crossDiffTool) MutationRuns(_, path string) bool { return path == "tests" }

// A diff-mode run keeps the adapter's reach into other packages' tests
// (#492): the wrapper answers as the adapter does, so the tests of another
// package can still be picked for the run. One that is no cross tester
// stays none.
func TestDiffingKeepsCrossTesting(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"go.mod": "module calc\n", "calc/calc.go": "package calc\n"})
	files := map[string]string{"calc/calc.go": "package calc\n\nvar x = 1\n"}

	cross, _ := Diffing(VCS, crossDiffTool{}, root, Rev("HEAD"), files)
	plain, _ := Diffing(VCS, diffTool{}, root, Rev("HEAD"), files)

	x, ok := cross.(lang.CrossTester)
	if !ok || !x.MutationRuns("calc", "tests") || x.MutationRuns("calc", "other") {
		t.Errorf("cross tester %v: want one that runs tests, not other", ok)
	}
	if _, ok := plain.(lang.CrossTester); ok {
		t.Error("an adapter that is no cross tester became one")
	}
}
