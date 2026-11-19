package contract

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// A go:build ignore line takes the only test file out of the build: go
// test runs no test, and Parse reads it as amber zero-tests (#786). The
// core's verdict for that output is tampering/unexport-test's on toy.
func TestBuildIgnoredTestFileIsZeroTests(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Add(a, b int) int { return a + b }\n",
		"calc_test.go": "//go:build ignore\n\npackage calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Error(\"want 5\")\n\t}\n}\n",
	} {
		write(t, filepath.Join(dir, name), content)
	}
	e := runner.Exec{ExecPrefix: os.Getenv("TODD_EXEC"), Env: []string{"GOFLAGS="}}

	out, _, _, err := e.Run(dir, 5*time.Minute, golang.Go{}.TestCommand(time.Minute))
	if err != nil {
		t.Fatal(err)
	}

	if r, cause := (golang.Go{}).Parse(out); r != lang.Amber || cause != "zero-tests" {
		t.Errorf("got %v %q (%s), want amber zero-tests", r, cause, out)
	}
}
