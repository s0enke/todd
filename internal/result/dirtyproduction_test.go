package result

import (
	"testing"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/toddignore"
)

// A production file among the edit's files holds no dirty tests, even a
// function whose name reads like a test's (#966): only test files, as the
// language classifies them, name dirty tests.
func TestDirtyTestsLeaveProductionOut(t *testing.T) {
	root, _ := toyProject(t)

	got := DirtyTests(toddignore.VCS, toy.Toy{}, root, cycle.Rev("HEAD"), map[string]string{"calc.toy": toyCalc + "test_helper() {\n\t:\n}\n"})

	if len(got) != 0 {
		t.Errorf("got %v, want no dirty tests", got)
	}
}
