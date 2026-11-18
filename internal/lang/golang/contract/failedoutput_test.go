package contract

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// A real go test run gives FailedOutput a failed test's message and a
// panicking test's stack under their own names (#802), a passed test none.
// GOFLAGS is cleared, as for the contract rows (#166).
func TestFailedOutputOfARealRun(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{
		"go.mod":      "module example.com/m\n\ngo 1.24\n",
		"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestFails(t *testing.T) { t.Errorf(\"want 1, got 2\") }\n\nfunc TestPasses(t *testing.T) {}\n",
		"b/b_test.go": "package b\n\nimport \"testing\"\n\nfunc TestPanics(t *testing.T) {\n\tvar m map[string]int\n\tm[\"x\"] = 1\n}\n",
	} {
		write(t, filepath.Join(dir, name), content)
	}
	e := runner.Exec{ExecPrefix: os.Getenv("TODD_EXEC"), Env: []string{"GOFLAGS="}}

	out, _, _, err := e.Run(dir, 5*time.Minute, golang.Go{}.TestCommand(time.Minute))
	if err != nil {
		t.Fatal(err)
	}

	got := golang.Go{}.FailedOutput(out)
	has := func(pkg, test, text string) bool {
		return slices.ContainsFunc(got, func(f lang.Failure) bool {
			return f.Package == pkg && f.Test == test && slices.ContainsFunc(f.Lines, func(l string) bool { return strings.Contains(l, text) })
		})
	}
	passed := slices.ContainsFunc(got, func(f lang.Failure) bool { return f.Test == "TestPasses" })
	if passed || !has("example.com/m/a", "TestFails", "want 1, got 2") || !has("example.com/m/b", "TestPanics", "panic: assignment to entry in nil map") {
		t.Errorf("got %q, want TestFails' message and TestPanics' panic, nothing of TestPasses", got)
	}
}
