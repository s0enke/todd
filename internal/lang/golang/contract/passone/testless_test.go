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

// Pass one lists the mutants of a package that only an e2e package tests,
// and runs none of them (#2130). It takes out those that do not compile, as
// the condition without ok, which leaves ok unused. The fixture must keep the
// assignment to ok: mutago leaves out a removal that takes all uses of a
// variable, and it counts an assignment as a use, but the compiler does not.
// The edit takes the check out of the only test: the deny shows that the
// other mutants went on to pass two.
// GOFLAGS is cleared, as for the contract rows (#166).
func TestATestOnlyEditListsTheMutantsOfAPackageWithoutTests(t *testing.T) {
	t.Parallel()
	e2e := func(body string) string {
		return "package e2e\n\nimport (\n\t\"testing\"\n\n\t\"example.com/calc/a\"\n)\n\nfunc TestAdd(t *testing.T) {\n" + body + "}\n"
	}
	dir := fixture.Committed(t, map[string]string{
		"go.mod":          "module example.com/calc\n\ngo 1.24\n",
		"a/a.go":          "package a\n\nfunc Add(x, y int) int {\n\tok := false\n\tif x > 0 {\n\t\tok = true\n\t}\n\tif ok || y > 0 {\n\t\treturn x + y\n\t}\n\treturn 0\n}\n",
		"e2e/add_test.go": e2e("\tif a.Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n"),
	})
	metrics := filepath.Join(t.TempDir(), "metrics.jsonl")

	got := check.Check(git.Adapter{}, golang.Go{}, runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_PASS_ONE=helper", "TODD_METRICS=" + metrics, "TODD_CACHE=" + t.TempDir(), "GOFLAGS="}), dir, "e2e/add_test.go", e2e("\ta.Add(2, 3)\n"))

	if got.Verdict != "deny" || got.Cause != "test-weakened" {
		t.Errorf("got %+v, want deny test-weakened", got)
	}
	lines := metricsNamed(t, metrics, "pass 1 run")
	if len(lines) == 0 {
		t.Fatal("no pass 1 run line, want the listing of a")
	}
	for _, m := range lines {
		if m["package"] != "a" || m["path"] != "listing" {
			t.Errorf("pass 1 run of %v by %v (%v), want only the listing of a", m["package"], m["path"], m)
		}
	}
	removed := metricsNamed(t, metrics, "pass 1 type-check removed")
	if len(removed) == 0 {
		t.Error("the type check removed no mutant, want the one that leaves ok unused")
	}
	for _, m := range removed {
		if m["line"] != 8.0 {
			t.Errorf("the type check removed %v, want only mutants of the condition with ok, line 8", m)
		}
	}
}
