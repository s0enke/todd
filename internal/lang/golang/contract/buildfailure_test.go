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

// A real go test run of a package whose tests do not build gives
// FailedOutput that package with the compiler's message (#827), through
// the build events its fail event names. GOFLAGS is cleared, as for the
// contract rows (#166).
func TestFailedOutputOfARealBuildFailure(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example.com/m\n\ngo 1.24\n")
	write(t, filepath.Join(dir, "a/a_test.go"), "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) { b() }\n")
	e := runner.Exec{ExecPrefix: os.Getenv("TODD_EXEC"), Env: []string{"GOFLAGS="}}

	out, _, _, err := e.Run(dir, 5*time.Minute, golang.Go{}.TestCommand(time.Minute))
	if err != nil {
		t.Fatal(err)
	}

	got := golang.Go{}.FailedOutput(out)
	if !slices.ContainsFunc(got, func(f lang.Failure) bool {
		return f.Package == "example.com/m/a" && f.Test == "" && slices.ContainsFunc(f.Lines, func(l string) bool { return strings.Contains(l, "a_test.go:5:") && strings.Contains(l, "undefined: b") })
	}) {
		t.Errorf("got %q, want example.com/m/a with the compiler's a_test.go:5 message", got)
	}
}
