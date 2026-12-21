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

// A test edit in a package without production code mutates only the code
// under inspection (#493): the lines its tests ran, not their whole
// function. TestAbs never runs Abs's negative branch, so that branch's
// mutant 0 + a never meets TestAbsNeg, which runs it; the comparison's
// mutant a <= 0 does. The exec prefix logs each test run's mutant.
// GOFLAGS is cleared, as for the contract rows (#166).
func TestTestOnlyRefactorMutatesOnlyTheLinesItsTestsRan(t *testing.T) {
	t.Parallel()
	e2e := func(name, call, want string) string {
		return "package e2e\n\nimport (\n\t\"testing\"\n\n\t\"example.com/calc\"\n)\n\nfunc " + name + "(t *testing.T) {\n\tif calc.Abs(" + call + ") != " + want + " {\n\t\tt.Fatal(\"want " + want + "\")\n\t}\n}\n"
	}
	log := filepath.Join(t.TempDir(), "mutants.log")
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	fixture.WriteFile(t, prefix, "#!/bin/sh\ncase \"$*\" in\n*mutago*) ;;\n*) grep -q '0 + a' calc.go 2>/dev/null && echo uncovered >> "+log+"\ngrep -q 'a <= 0' calc.go 2>/dev/null && echo covered >> "+log+" ;;\nesac\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	dir := fixture.Committed(t, map[string]string{
		"go.mod":          "module example.com/calc\n\ngo 1.24\n",
		"calc.go":         "package calc\n\nfunc Abs(a int) int {\n\tif a < 0 {\n\t\ta = 0 - a\n\t}\n\treturn a\n}\n",
		"e2e/abs_test.go": e2e("TestAbs", "2", "2"),
		"e2e/neg_test.go": e2e("TestAbsNeg", "-2", "2"),
	})

	got := check.Check(base.MapsFor, base.Kept, git.Adapter{}, golang.Go{}, runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=" + prefix, "GOFLAGS="}), dir, "e2e/abs_test.go", e2e("TestAbsFromOutside", "2", "2"))

	if got.Verdict != "allow" || got.Cause != "refactor" {
		t.Fatalf("got %+v, want allow refactor", got)
	}
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if runs := string(b); !strings.Contains(runs, "covered") || strings.Contains(runs, "uncovered") {
		t.Errorf("mutant runs %q: want a <= 0 run, never 0 + a", runs)
	}
}
