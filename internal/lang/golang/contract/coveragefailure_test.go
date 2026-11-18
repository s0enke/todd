package contract

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// A coverage run whose test fails still writes its profile, and gives
// FailedOutput that test's output (#802). GOFLAGS is cleared, as for the
// contract rows (#166).
func TestCoverageRunLeavesAFailedTestsOutput(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example.com/m\n\ngo 1.24\n")
	write(t, filepath.Join(dir, "a/a.go"), "package a\n\nfunc One() int { return 2 }\n")
	write(t, filepath.Join(dir, "a/a_test.go"), "package a\n\nimport \"testing\"\n\nfunc TestOne(t *testing.T) {\n\tif One() != 1 {\n\t\tt.Errorf(\"want 1\")\n\t}\n}\n")
	argv, profile := golang.Go{}.Coverage("a", []string{"TestOne"})
	e := runner.Exec{ExecPrefix: os.Getenv("TODD_EXEC"), Env: []string{"GOFLAGS="}}

	out, exit, _, err := e.Run(dir, 5*time.Minute, argv)

	_, perr := os.Stat(filepath.Join(dir, profile))
	failed := slices.ContainsFunc(golang.Go{}.FailedOutput(out), func(f lang.Failure) bool {
		return f.Package == "example.com/m/a" && f.Test == "TestOne" && slices.ContainsFunc(f.Lines, func(l string) bool { return l == "    a_test.go:7: want 1" })
	})
	if err != nil || exit == 0 || perr != nil || !failed {
		t.Errorf("exit %d (%v), profile %v, failed output %v; want a failed run with a profile and TestOne's output", exit, err, perr, failed)
	}
}
