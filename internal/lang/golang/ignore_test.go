package golang

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// A line that only reads runtime.GOMAXPROCS gets no mutants: any n < 1
// only reads the setting, so 0 -> -1 is a mutant no test can detect (#109).
// Debt: a source line pattern in mutago's config, not the resolved call.
func TestMutationSkipsReadingGOMAXPROCS(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nimport \"runtime\"\n\nfunc Add(a, b int) int {\n\tlimit := runtime.GOMAXPROCS(0)\n\t_ = limit\n\treturn a + b\n}\n",
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
	})

	mutants, problem := mutation.List(toddignore.VCS, Go{}, runner.LoadConfig(), root, nil, ".", []string{"Add"})

	if problem != "" {
		t.Fatal(problem)
	}
	add := false
	for _, m := range mutants {
		if m.Line == 6 {
			t.Errorf("mutant on the line that reads GOMAXPROCS: %+v", m)
		}
		add = add || m.Line == 8
	}
	if !add {
		t.Errorf("no mutant of a + b: %+v", mutants)
	}
}
