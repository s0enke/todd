package cycle

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// testsDiffTool is a diffTool whose diff-mode run of only some tests names
// its dir, tests and limit.
type testsDiffTool struct{ diffTool }

func (testsDiffTool) TestsDiffMutation(dir string, tests []string, limit time.Duration) ([]string, string) {
	return []string{"tests", dir, strings.Join(tests, ","), limit.String()}, "tests.json"
}

// A diff-mode run of only some tests is the tool's own, in the base repo,
// with the tests and limit it is given (#496): funcs are ignored, the diff
// names the lines.
func TestDiffingTestsMutationRunsOnlyTheTests(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"go.mod": "module calc\n", "calc/calc.go": "package calc\n"})
	l, _ := Diffing(VCS, testsDiffTool{}, root, Rev("HEAD"), map[string]string{"calc/calc.go": "package calc\n\nvar x = 1\n"})

	argv, report := l.(lang.TestsMutator).TestsMutation("calc", []string{"Add"}, []string{"TestAdd"}, 30*time.Second)

	if want := runner.BaseRepo([]string{"tests", "calc", "TestAdd", "30s"}); !slices.Equal(argv, want) || report != "tests.json" {
		t.Errorf("argv %q, report %q; want %q, tests.json", argv, report, want)
	}
}
