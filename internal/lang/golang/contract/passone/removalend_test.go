package passone

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// The end of a removal runs against the last green, whose map has the test
// that the edit deletes. The run names only tests of its own tree (#2128), so
// it goes through the pass-one helper, with no reason. This is the wiring
// with Go's real tools; unit tests in refactor and mutation pin the logic.
func TestTheEndOfARemovalRunsTheTestsOfItsTree(t *testing.T) {
	t.Parallel()
	const (
		fee     = "\tif Fee(50) != 5 {\n\t\tt.Fatal(\"fee\")\n\t}\n"
		free    = "\tif Fee(200) != 0 {\n\t\tt.Fatal(\"free\")\n\t}\n"
		neg     = "\tif Neg(4) != -4 {\n\t\tt.Fatal(\"neg\")\n\t}\n"
		negCode = "\nfunc Neg(a int) int {\n\treturn -a\n}\n"
		before  = "package calc\n\nfunc Fee(n int) int {\n\tf := n / 10\n\tif n > 100 {\n\t\tf = 0\n\t}\n\treturn f\n}\n"
		after   = "package calc\n\nfunc Fee(n int) int {\n\tf := n / 10\n\treturn f\n}\n"
	)
	for _, tc := range []struct {
		name, more     string // more is production code beside Fee
		tests, left    string // the test file, and what the last step leaves of it
		verdict, cause string
	}{
		{
			"another test runs the function", "",
			opsTests([2]string{"TestFee", fee}, [2]string{"TestFeeFree", free}), opsTests([2]string{"TestFee", fee}),
			"allow", "refactor",
		},
		{
			"the only test of the function, which checked the rest too", negCode,
			opsTests([2]string{"TestNeg", neg}, [2]string{"TestFeeFree", fee + free}), opsTests([2]string{"TestNeg", neg}),
			"deny", "test-weakened",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := fixture.Committed(t, map[string]string{
				"go.mod":              "module example.com/calc\n\ngo 1.24\n",
				"calc/calc.go":        before + tc.more,
				"calc/calc_test.go":   tc.tests,
				"other/other.go":      "package other\n\nfunc Two() int {\n\treturn 2\n}\n",
				"other/other_test.go": "package other\n\nimport \"testing\"\n\nfunc TestTwo(t *testing.T) {\n\tif Two() != 2 {\n\t\tt.Fatal(\"two\")\n\t}\n}\n",
			})
			cache, metrics := t.TempDir(), filepath.Join(t.TempDir(), "metrics.jsonl")
			env := []string{"TODD_TEST_TIMEOUT=60s", "TODD_PASS_ONE=helper", "TODD_CACHE=" + cache, "GOFLAGS="}
			if got := check.Check(git.Adapter{}, golang.Go{}, runner.ConfigFrom(env), dir, "calc/calc.go", after+tc.more); got.Verdict != "allow" || got.Cause != "removal" {
				t.Fatalf("the code's deletion: got %+v, want allow removal", got)
			}
			fixture.WriteFile(t, filepath.Join(dir, "calc/calc.go"), after+tc.more)

			got := check.Check(git.Adapter{}, golang.Go{}, runner.ConfigFrom(append(env, "TODD_METRICS="+metrics)), dir, "calc/calc_test.go", tc.left)

			if got.Verdict != tc.verdict || got.Cause != tc.cause {
				t.Errorf("got %+v, want %s %s", got, tc.verdict, tc.cause)
			}
			runs := metricsNamed(t, metrics, "pass 1 run")
			if len(runs) == 0 {
				t.Error("no pass 1 run")
			}
			for _, r := range runs {
				if r["path"] != "helper" || r["preamble why"] != nil {
					t.Errorf("pass 1 run %v; want the path helper, with no reason", r)
				}
			}
		})
	}
}
