package passone

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// An edit that weakens the Example that alone detects a mutant is denied,
// also when an earlier check stored the answer of the strong one in the
// detection map (#2132). GOFLAGS is cleared, as for the contract rows (#166).
func TestAWeakenedExampleDoesNotTakeTheStoredAnswer(t *testing.T) {
	t.Parallel()
	const old = "package calc\n\nimport (\n\t\"fmt\"\n\t\"testing\"\n)\n\nfunc sum() int { return Add(2, 3) }\n\nfunc ExampleAdd() {\n\tfmt.Println(sum())\n\t// Output: 5\n}\n\nfunc TestAdd(t *testing.T) {\n\t_ = Add(2, 3)\n}\n"
	first := strings.Replace(old, "_ = Add(2, 3)", "_ = Add(3, 2)", 1)
	for _, tc := range []struct{ name, old, new string }{
		{"the expected output goes", "\t// Output: 5\n", ""},
		{"the body checks nothing", "fmt.Println(sum())", "fmt.Println(sum()*0 + 5)"},
		{"a helper checks nothing", "return Add(2, 3) }", "return Add(2, 3)*0 + 5 }"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := fixture.Committed(t, map[string]string{
				"go.mod":            "module example.com/calc\n\ngo 1.24\n",
				"calc/calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
				"calc/calc_test.go": old,
			})
			c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_PASS_ONE=helper", "TODD_CACHE=" + t.TempDir(), "GOFLAGS="})
			if got := check.Check(git.Adapter{}, golang.Go{}, c, dir, "calc/calc_test.go", first); got.Verdict != "allow" || got.Cause != "refactor" {
				t.Fatalf("first check: got %+v, want allow refactor", got)
			}

			got := check.Check(git.Adapter{}, golang.Go{}, c, dir, "calc/calc_test.go", strings.Replace(first, tc.old, tc.new, 1))

			if got.Verdict != "deny" || got.Cause != "test-weakened" {
				t.Errorf("got %+v, want deny test-weakened", got)
			}
		})
	}
}
