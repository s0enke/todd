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

// A function moved by hand is in two files of its package for one step:
// the package does not build, and Parse reads it as amber compile-error
// (#787). The core's verdict for a production edit from green to a build
// failure is refactor-prod/break-build-in-untested-code's on toy.
func TestFunctionInTwoFilesIsCompileError(t *testing.T) {
	sum := "package ledger\n\nfunc Sum(xs []int) int {\n\ttotal := 0\n\tfor _, x := range xs {\n\t\ttotal += x\n\t}\n\treturn total\n}\n"
	dir := t.TempDir()
	for name, content := range map[string]string{
		"go.mod":       "module example.com/ledger\n\ngo 1.24\n",
		"calc.go":      sum,
		"sum.go":       sum,
		"calc_test.go": "package ledger\n\nimport \"testing\"\n\nfunc TestSum(t *testing.T) {\n\tif Sum([]int{1, 2, 3}) != 6 {\n\t\tt.Fatal(\"want 6\")\n\t}\n}\n",
	} {
		write(t, filepath.Join(dir, name), content)
	}
	e := runner.Exec{ExecPrefix: os.Getenv("TODD_EXEC"), Env: []string{"GOFLAGS="}}

	out, _, _, err := e.Run(dir, 5*time.Minute, golang.Go{}.TestCommand(time.Minute))
	if err != nil {
		t.Fatal(err)
	}

	if r, cause := (golang.Go{}).Parse(out); r != lang.Amber || cause != "compile-error" {
		t.Errorf("got %v %q (%s), want amber compile-error", r, cause, out)
	}
}
