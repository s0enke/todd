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

// funcsDiffTool is a testsDiffTool whose diff mode can narrow to funcs,
// naming them ("<nil>": the whole package).
type funcsDiffTool struct{ testsDiffTool }

var _ lang.FuncsDiffMutator = funcsDiffTool{}

func named(funcs []string) string {
	if funcs == nil {
		return "<nil>"
	}
	return strings.Join(funcs, ",")
}

func (funcsDiffTool) DiffMutationOf(dir string, funcs []string) ([]string, string) {
	return []string{"of", dir, named(funcs)}, "of.json"
}

func (funcsDiffTool) TestsDiffMutationOf(dir string, funcs, tests []string, limit time.Duration) ([]string, string) {
	return []string{"tests of", dir, named(funcs), strings.Join(tests, ","), limit.String()}, "tests-of.json"
}

// Where the tool's diff mode narrows to functions, a run of some of a
// package's functions mutates only the changed lines in them (#754), so
// shards of the functions split the diff. The whole package (nil funcs, a
// change outside any function) stays the whole diff.
func TestDiffingNarrowsToFuncs(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"go.mod": "module calc\n", "calc/calc.go": "package calc\n"})
	l, _ := Diffing(VCS, funcsDiffTool{}, root, Rev("HEAD"), map[string]string{"calc/calc.go": "package calc\n\nvar x = 1\n"})
	for _, funcs := range [][]string{{"Add", "Sub"}, nil} {
		argv, report := l.Mutation("calc", funcs)
		if want := runner.BaseRepo([]string{"of", "calc", named(funcs)}); !slices.Equal(argv, want) || report != "of.json" {
			t.Errorf("Mutation(calc, %v) = %q, %q; want %q, of.json", funcs, argv, report, want)
		}
		argv, report = l.(lang.TestsMutator).TestsMutation("calc", funcs, []string{"TestAdd"}, 30*time.Second)
		if want := runner.BaseRepo([]string{"tests of", "calc", named(funcs), "TestAdd", "30s"}); !slices.Equal(argv, want) || report != "tests-of.json" {
			t.Errorf("TestsMutation(calc, %v) = %q, %q; want %q, tests-of.json", funcs, argv, report, want)
		}
	}
}
