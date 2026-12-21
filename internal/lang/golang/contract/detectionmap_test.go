package contract

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// Two cuts in a row of a test-only package, on the same production code
// (#657, Q94): the second takes pass one from the detection map the first
// filled, so it calls mutago not once. Both cuts' tests ran only Add, so
// the second mutates no function the first did not. The exec prefix logs
// each mutation run. GOFLAGS is cleared, as for the contract rows (#166).
func TestSecondCutCallsNoMutago(t *testing.T) {
	t.Parallel()
	e2e := func(want string) string {
		return "package e2e\n\nimport (\n\t\"testing\"\n\n\t\"example.com/calc\"\n)\n\nfunc TestE2E(t *testing.T) {\n\tif calc.Add(2, 3) != 5 {\n\t\tt.Fatal(\"" + want + "\")\n\t}\n}\n"
	}
	log := filepath.Join(t.TempDir(), "mutated.log")
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	fixture.WriteFile(t, prefix, "#!/bin/sh\ncase \"$*\" in\n*mutago*) echo >> "+log+" ;;\nesac\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	dir := fixture.Committed(t, map[string]string{
		"go.mod":          "module example.com/calc\n\ngo 1.24\n",
		"calc.go":         "package calc\n\nfunc Add(a, b int) int { return a + b }\n",
		"calc_test.go":    "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
		"e2e/add_test.go": e2e("want 5"),
	})
	env := []string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=" + prefix, "TODD_CACHE=" + t.TempDir(), "GOFLAGS="}
	check := func(content string) {
		t.Helper()
		if got := check.Check(base.MapsFor, base.Kept, git.Adapter{}, golang.Go{}, runner.ConfigFrom(env), dir, "e2e/add_test.go", content); got.Verdict != "allow" || got.Cause != "refactor" {
			t.Fatalf("got %+v, want allow refactor", got)
		}
	}
	check(e2e("Add(2, 3) should be 5"))
	first := runs(t, log)
	fixture.WriteFile(t, filepath.Join(dir, "e2e/add_test.go"), e2e("Add(2, 3) should be 5"))

	check(e2e("Add(2, 3) must be 5"))

	if n := runs(t, log) - first; first == 0 || n != 0 {
		t.Errorf("mutation runs: first cut %d, second %d; want some, then none", first, n)
	}
}

// runs counts the mutation runs logged at path; none if it is missing.
func runs(t *testing.T, path string) int {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return strings.Count(string(b), "\n")
}
