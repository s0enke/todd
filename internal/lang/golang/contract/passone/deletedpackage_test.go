package passone

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// The only test file of a package without production code is deleted in a
// removal. go list does not list the package any more, but the last green's
// map has its test. The run against the last green does not name it (#2128).
// Another test changes too, so that the map of the tree has a part that ran
// anew: a map that is only moved still lists the package, without its test.
func TestTheEndOfARemovalAfterATestPackageIsDeleted(t *testing.T) {
	t.Parallel()
	const (
		fee    = "\tif Fee(50) != 5 {\n\t\tt.Fatal(\"fee\")\n\t}\n"
		free   = "\tif Fee(200) != 0 {\n\t\tt.Fatal(\"free\")\n\t}\n"
		before = "package calc\n\nfunc Fee(n int) int {\n\tf := n / 10\n\tif n > 100 {\n\t\tf = 0\n\t}\n\treturn f\n}\n"
		after  = "package calc\n\nfunc Fee(n int) int {\n\tf := n / 10\n\treturn f\n}\n"
		two    = "package other\n\nimport \"testing\"\n\nfunc TestTwo(t *testing.T) {\n\tif Two() != 2 {\n\t\tt.Fatal(\"two\")\n\t}\n}\n"
		got2   = "package other\n\nimport \"testing\"\n\nfunc TestTwo(t *testing.T) {\n\tif got := Two(); got != 2 {\n\t\tt.Fatal(\"two\")\n\t}\n}\n"
	)
	dir := fixture.Committed(t, map[string]string{
		"go.mod":              "module example.com/calc\n\ngo 1.24\n",
		"calc/calc.go":        before,
		"calc/calc_test.go":   opsTests([2]string{"TestFee", fee}, [2]string{"TestFeeFree", free}),
		"other/other.go":      "package other\n\nfunc Two() int {\n\treturn 2\n}\n",
		"other/other_test.go": two,
		"e2e/e2e_test.go":     "package e2e\n\nimport \"testing\"\n\nfunc TestE2E(t *testing.T) {\n\tif len(t.Name()) != 7 {\n\t\tt.Fatal(\"name\")\n\t}\n}\n",
	})
	metrics := filepath.Join(t.TempDir(), "metrics.jsonl")
	env := []string{"TODD_TEST_TIMEOUT=60s", "TODD_PASS_ONE=helper", "TODD_CACHE=" + t.TempDir(), "GOFLAGS="}
	if got := check.Check(git.Adapter{}, golang.Go{}, runner.ConfigFrom(env), dir, "calc/calc.go", after); got.Verdict != "allow" || got.Cause != "removal" {
		t.Fatalf("the code's deletion: got %+v, want allow removal", got)
	}
	fixture.WriteFile(t, filepath.Join(dir, "calc/calc.go"), after)
	fixture.WriteFile(t, filepath.Join(dir, "other/other_test.go"), got2)
	if err := os.RemoveAll(filepath.Join(dir, "e2e")); err != nil {
		t.Fatal(err)
	}

	got := check.Check(git.Adapter{}, golang.Go{}, runner.ConfigFrom(append(env, "TODD_METRICS="+metrics)), dir, "calc/calc_test.go", opsTests([2]string{"TestFee", fee}))

	if got.Verdict != "allow" || got.Cause != "refactor" {
		t.Errorf("got %+v, want allow refactor", got)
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
}
