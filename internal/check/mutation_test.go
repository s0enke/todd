package check

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang/golang"
)

// The mutation tool first runs every test of the package once, unmutated. A
// per-mutant timeout measured on fewer tests (the affected ones) must not
// fail that run (#309).
func TestMutationBaselineOutlastsPerMutant(t *testing.T) {
	root := committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"calc_test.go": "package calc\n\nimport (\n\t\"testing\"\n\t\"time\"\n)\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n\nfunc TestSlow(t *testing.T) {\n\ttime.Sleep(2 * time.Second)\n}\n",
	})
	l := golang.Go{}

	_, problem := mutantSet(l, LoadConfig(), l.ParseSurvivors, root, ".", nil, time.Second, []string{"Add"})

	if problem != "" {
		t.Error(problem)
	}
}
