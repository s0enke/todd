package mutation

import (
	"testing"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// astrayReport is a mutation run whose report has one survivor in Add
// whose diff does not apply.
type astrayReport struct{ lang.Language }

func (astrayReport) Mutation(string, []string) ([]string, string) {
	report := `{"escaped":[{"mutator":{"mutatorName":"arithmetic/base","originalFilePath":"calc.go","originalStartLine":4},"diff":"@@ -4 +4 @@\n-\treturn a * b\n+\treturn a - b\n"}]}`
	return []string{"sh", "-c", `printf %s "$1" > report.json`, "sh", report}, "report.json"
}

// A second pass that fails after a first that worked is a problem, never
// a pass without survivors.
func TestSurvivorsSecondPassFails(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) { _ = Add(2, 3) }\n",
	})
	mutator := astrayReport{golang.Go{}}

	left, problem := SurvivorsWith(golang.Go{}, mutator, runner.LoadConfig(), root, nil, nil, map[string]cycle.Target{".": {Whole: true}}, func(lang.Mutant) bool { return true })

	if problem == "" {
		t.Errorf("survivors %v; want a problem: the second pass could not apply the mutant", left)
	}
}
