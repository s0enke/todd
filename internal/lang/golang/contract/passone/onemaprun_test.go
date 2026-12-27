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

// A test edit in a package without production code that runs two packages
// starts pass one of both at once, and both ask for the edited tree's
// coverage map: its tests run once (#2067). GOFLAGS is cleared, as for the
// contract rows (#166).
func TestATestOnlyEditOverTwoPackagesMapsItsTreeOnce(t *testing.T) {
	t.Parallel()
	production := func(name string) string {
		return "package " + name + "\n\nfunc Add(x, y int) int {\n\treturn x + y\n}\n"
	}
	own := func(name string) string {
		return "package " + name + "\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	}
	e2e := func(x, sum string) string {
		return "package e2e\n\nimport (\n\t\"testing\"\n\n\t\"example.com/calc/a\"\n\t\"example.com/calc/b\"\n)\n\nfunc TestBoth(t *testing.T) {\n\tif a.Add(" + x + ", 3) != " + sum + " || b.Add(" + x + ", 3) != " + sum + " {\n\t\tt.Fatal(\"want " + sum + "\")\n\t}\n}\n"
	}
	dir := fixture.Committed(t, map[string]string{
		"go.mod":           "module example.com/calc\n\ngo 1.24\n",
		"a/a.go":           production("a"),
		"a/a_test.go":      own("a"),
		"b/b.go":           production("b"),
		"b/b_test.go":      own("b"),
		"e2e/both_test.go": e2e("2", "5"),
	})
	metrics := filepath.Join(t.TempDir(), "metrics.jsonl")

	got := check.Check(git.Adapter{}, golang.Go{}, runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_PASS_ONE=helper", "TODD_METRICS=" + metrics, "GOFLAGS="}), dir, "e2e/both_test.go", e2e("4", "7"))

	if got.Verdict != "allow" || got.Cause != "refactor" {
		t.Fatalf("got %+v, want allow refactor", got)
	}
	var edited []map[string]any // the last green's map is a full one
	for _, m := range metricsNamed(t, metrics, "coverage map") {
		if m["cached"] == "stale" {
			edited = append(edited, m)
		}
	}
	if len(edited) != 1 {
		t.Errorf("%d map runs of the edited tree, want 1: %v", len(edited), edited)
	}
}
