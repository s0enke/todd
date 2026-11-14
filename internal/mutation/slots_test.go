package mutation

import (
	"runtime"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// Each mutant's run frees its slot: with one slot, the second of two
// mutants waits for the first, then is judged too.
func TestDetectedByFreesSlots(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	procs := runtime.GOMAXPROCS(1)
	t.Cleanup(func() { runtime.GOMAXPROCS(procs) })
	calc := "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n\nfunc Sub(a, b int) int {\n\treturn a - b\n}\n"
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      calc,
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n\nfunc TestSub(t *testing.T) { _ = Sub(5, 3) }\n",
	})
	add := lang.Mutant{File: "calc.go", Line: 4, Mutator: "arithmetic/base", Diff: "@@ -4 +4 @@\n-\treturn a + b\n+\treturn a - b\n"}
	sub := lang.Mutant{File: "calc.go", Line: 8, Mutator: "arithmetic/base", Diff: "@@ -8 +8 @@\n-\treturn a - b\n+\treturn a + b\n"}

	left, by, problem := DetectedBy(golang.Go{}, runner.LoadConfig(), root, map[string]string{"calc.go": calc}, []lang.Mutant{add, sub})

	if problem != "" || !slices.Equal(left, []lang.Mutant{sub}) || len(by) != 1 {
		t.Errorf("survivors %v, detected by %v, problem %q; want sub, and add detected", left, by, problem)
	}
}
