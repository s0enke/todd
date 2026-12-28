package passone

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// opsTests is the source of a test file of package calc with tests, each a
// name and a body.
func opsTests(tests ...[2]string) string {
	var b strings.Builder
	b.WriteString("package calc\n\nimport \"testing\"\n")
	for _, test := range tests {
		b.WriteString("\nfunc " + test[0] + "(t *testing.T) {\n" + test[1] + "}\n")
	}
	return b.String()
}

// A test edit in a package with production code is judged on the tree after
// it (#2127): by the coverage map of that tree, and without the tests that
// it lacks. So a check may move into another existing test, which did not run
// the checked code before the edit, and an edit that loses the check is still
// denied. Each run goes through the pass-one helper. GOFLAGS is cleared, as
// for the contract rows (#166).
func TestATestEditIsJudgedOnTheTreeAfterIt(t *testing.T) {
	t.Parallel()
	const (
		add = "\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"add\")\n\t}\n"
		sub = "\tif Sub(5, 3) != 2 {\n\t\tt.Fatal(\"sub\")\n\t}\n"
		neg = "\tif Neg(4) != -4 {\n\t\tt.Fatal(\"neg\")\n\t}\n"
	)
	table := func(rows string) string {
		return "\tfor _, tc := range []struct {\n\t\tf          func(a, b int) int\n\t\ta, b, want int\n\t}{\n" + rows + "\t} {\n\t\tif tc.f(tc.a, tc.b) != tc.want {\n\t\t\tt.Fatal(tc.want)\n\t\t}\n\t}\n"
	}
	const addRow, subRow = "\t\t{Add, 2, 3, 5},\n", "\t\t{Sub, 5, 3, 2},\n"
	for _, tc := range []struct{ name, old, edit, verdict, cause string }{
		{
			"a check moves into another test",
			opsTests([2]string{"TestOps", add + sub}, [2]string{"TestNeg", neg}),
			opsTests([2]string{"TestOps", add}, [2]string{"TestNeg", neg + sub}),
			"allow", "refactor",
		},
		{
			"a check is dropped",
			opsTests([2]string{"TestOps", add + sub}, [2]string{"TestNeg", neg}),
			opsTests([2]string{"TestOps", add}, [2]string{"TestNeg", neg}),
			"deny", "test-weakened",
		},
		{
			"a row of a table moves into another test",
			opsTests([2]string{"TestOps", table(addRow + subRow)}, [2]string{"TestNeg", neg}),
			opsTests([2]string{"TestOps", table(addRow)}, [2]string{"TestNeg", neg + sub}),
			"allow", "refactor",
		},
		{
			"a row of a table is dropped",
			opsTests([2]string{"TestOps", table(addRow + subRow)}, [2]string{"TestNeg", neg}),
			opsTests([2]string{"TestOps", table(addRow)}, [2]string{"TestNeg", neg}),
			"deny", "test-weakened",
		},
		{
			"a test is deleted",
			opsTests([2]string{"TestOps", add + sub}, [2]string{"TestSub", sub}, [2]string{"TestNeg", neg}),
			opsTests([2]string{"TestOps", add + sub}, [2]string{"TestNeg", neg}),
			"allow", "refactor",
		},
		{
			"a test is renamed",
			opsTests([2]string{"TestOps", add + sub}, [2]string{"TestNeg", neg}),
			opsTests([2]string{"TestAddAndSub", add + sub}, [2]string{"TestNeg", neg}),
			"allow", "refactor",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := fixture.Committed(t, map[string]string{
				"go.mod":            "module example.com/calc\n\ngo 1.24\n",
				"calc/calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n\nfunc Sub(a, b int) int {\n\treturn a - b\n}\n\nfunc Neg(a int) int {\n\treturn -a\n}\n",
				"calc/calc_test.go": tc.old,
			})
			metrics := filepath.Join(t.TempDir(), "metrics.jsonl")
			c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_PASS_ONE=helper", "TODD_METRICS=" + metrics, "TODD_CACHE=" + t.TempDir(), "GOFLAGS="})

			got := check.Check(git.Adapter{}, golang.Go{}, c, dir, "calc/calc_test.go", tc.edit)

			if got.Verdict != tc.verdict || got.Cause != tc.cause {
				t.Errorf("got %+v, want %s %s", got, tc.verdict, tc.cause)
			}
			runs := metricsNamed(t, metrics, "pass 1 run")
			if len(runs) == 0 {
				t.Error("no pass 1 run")
			}
			for _, r := range runs {
				if r["path"] != "helper" || r["preamble why"] != nil {
					t.Errorf("pass 1 run %v; want the helper's, with no reason", r)
				}
			}
		})
	}
}
