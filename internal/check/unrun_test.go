package check

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// A changed statement no test runs is denied before any mutation, naming
// its line (#260): even `return nil`, which has no mutant. A changed comment
// in code no test runs is no statement: the refactor goes on as before.
func TestUnrunChangedStatementDenied(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	checkTest := "package calc\n\nimport \"testing\"\n\nfunc TestCheck(t *testing.T) {\n\tif Check(-1) == nil {\n\t\tt.Fatal(\"want an error\")\n\t}\n\tif Check(1) != nil {\n\t\tt.Fatal(\"want none\")\n\t}\n}\n"
	addTest := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	add := "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n"
	sub := func(comment string) string {
		return add + "\n// Sub is not tested.\nfunc Sub(a, b int) int {\n\t// " + comment + "\n\treturn a - b\n}\n"
	}
	for _, c := range []struct {
		name    string
		head    map[string]string
		edit    string
		verdict judge.Verdict
	}{
		{
			"red to green, an unrun return nil",
			map[string]string{"calc.go": "package calc\n\nfunc Check(a int) error {\n\treturn nil\n}\n", "calc_test.go": checkTest},
			"package calc\n\nimport \"errors\"\n\nfunc Check(a int) error {\n\tif a < 0 {\n\t\treturn errors.New(\"negative\")\n\t}\n\tif a > 100 {\n\t\treturn nil\n\t}\n\treturn nil\n}\n",
			judge.Denied("over-implemented", "this edit does more than the tests demand: no test runs calc.go:10: delete that code or first write a test that needs it"),
		},
		{
			"green to green, an unrun branch",
			map[string]string{"calc.go": add, "calc_test.go": addTest},
			"package calc\n\nfunc Add(a, b int) int {\n\tif a < 0 {\n\t\treturn b + a\n\t}\n\treturn a + b\n}\n",
			judge.Denied("untested-change", "no test runs calc.go:5: first write a test that runs the change"),
		},
		{
			"green to green, a comment in code no test runs",
			map[string]string{"calc.go": sub("subtract"), "calc_test.go": addTest},
			// and a tested change, so the edit is not code-unchanged (Q85)
			"package calc\n\nfunc Add(a, b int) int {\n\treturn b + a\n}\n\n// Sub is not tested.\nfunc Sub(a, b int) int {\n\t// b from a\n\treturn a - b\n}\n",
			judge.Verdict{Verdict: "allow", Cause: "refactor", After: "green"},
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{"go.mod": "module example.com/calc\n\ngo 1.24\n", "calc.go": c.head["calc.go"], "calc_test.go": c.head["calc_test.go"]})

			got := Check(golang.Go{}, runner.LoadConfig(), root, "calc.go", c.edit)

			if got != c.verdict {
				t.Errorf("got %+v, want %+v", got, c.verdict)
			}
		})
	}
}
