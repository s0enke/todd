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
// it goes through the pass-one helper, with no reason. If the package has no
// test left, pass one only lists the mutants. The code that is left
// has lost its test only if the deleted one detected a mutant of it at the
// last green: TestFeeFree with only the check of Fee(200) did not, as the
// removed line set that result.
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
		path           string // of pass one: without a test left, it only lists the mutants
	}{
		{
			"another test runs the function", "",
			opsTests([2]string{"TestFee", fee}, [2]string{"TestFeeFree", free}), opsTests([2]string{"TestFee", fee}),
			"allow", "refactor", "helper",
		},
		{
			"the only test of the function, which detected nothing of the rest", negCode,
			opsTests([2]string{"TestNeg", neg}, [2]string{"TestFeeFree", free}), opsTests([2]string{"TestNeg", neg}),
			"allow", "refactor", "helper",
		},
		{
			"the only test of the function, which checked the rest too", negCode,
			opsTests([2]string{"TestNeg", neg}, [2]string{"TestFeeFree", fee + free}), opsTests([2]string{"TestNeg", neg}),
			"deny", "test-weakened", "helper",
		},
		{
			"the only test of the package, which checked the rest too", "",
			opsTests([2]string{"TestFeeFree", fee + free}), "package calc\n",
			"deny", "test-weakened", "listing",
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
				if r["path"] != tc.path || r["preamble why"] != nil {
					t.Errorf("pass 1 run %v; want the path %s, with no reason", r, tc.path)
				}
			}
		})
	}
}

// A test deleted outside the guard is judged at the next production edit
// (#1579): its verdict does not change with the source of the map (#2128). A
// green check before the deletion records the last green, which has the test:
// without a record, the tree of the first check is the base.
func TestARefactorAfterATestDeletedOutsideTheGuard(t *testing.T) {
	t.Parallel()
	const (
		add = "\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"add\")\n\t}\n"
		sub = "\tif Sub(5, 3) != 2 {\n\t\tt.Fatal(\"sub\")\n\t}\n"
		src = "package calc\n\nfunc Sub(a, b int) int {\n\treturn a - b\n}\n\nfunc Add(a, b int) int {\n"
	)
	for _, tc := range []struct{ name, tests, left, verdict, cause string }{
		{
			"another test has its check",
			opsTests([2]string{"TestOps", add + sub}, [2]string{"TestSub", sub}), opsTests([2]string{"TestOps", add + sub}),
			"allow", "refactor",
		},
		{
			"no other test has its check",
			opsTests([2]string{"TestAdd", add}, [2]string{"TestSub", sub}), opsTests([2]string{"TestAdd", add}),
			"deny", "test-weakened",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := fixture.Committed(t, map[string]string{
				"go.mod":            "module example.com/calc\n\ngo 1.24\n",
				"calc/calc.go":      src + "\treturn a + b\n}\n",
				"calc/calc_test.go": tc.tests,
			})
			c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_PASS_ONE=helper", "TODD_CACHE=" + t.TempDir(), "GOFLAGS="})
			green := src + "\tsum := a + b\n\treturn sum\n}\n"
			if first := check.Check(git.Adapter{}, golang.Go{}, c, dir, "calc/calc.go", green); first.Verdict != "allow" || first.Cause != "refactor" {
				t.Fatalf("the green check: got %+v, want allow refactor", first)
			}
			fixture.WriteFile(t, filepath.Join(dir, "calc/calc.go"), green)
			fixture.WriteFile(t, filepath.Join(dir, "calc/calc_test.go"), tc.left)

			got := check.Check(git.Adapter{}, golang.Go{}, c, dir, "calc/calc.go", src+"\ttotal := a + b\n\treturn total\n}\n")

			if got.Verdict != tc.verdict || got.Cause != tc.cause {
				t.Errorf("got %+v, want %s %s", got, tc.verdict, tc.cause)
			}
		})
	}
}
