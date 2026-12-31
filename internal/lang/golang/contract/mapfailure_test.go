package contract

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// A map run of the units helper gives FailedOutput each failed unit's own
// output (#802), a passed unit none. GOFLAGS is cleared, as for the
// contract rows (#166).
func TestMapRunLeavesAFailedUnitsOutput(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"go.mod":      "module example.com/m\n\ngo 1.24\n",
		"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestFails(t *testing.T) { t.Errorf(\"want 1, got 2\") }\n\nfunc TestPasses(t *testing.T) {}\n",
	}
	a := golang.Go{}.Units(time.Minute, nil)
	for name, content := range a.Files {
		files[name] = string(content)
	}
	for name, content := range files {
		write(t, filepath.Join(dir, name), content)
	}
	e := runner.Exec{ExecPrefix: os.Getenv("TODD_EXEC"), Env: []string{"GOFLAGS="}, Stdin: a.Stdin}

	out, _, _, err := e.Run(dir, 5*time.Minute, a.Argv)
	if err != nil {
		t.Fatal(err)
	}

	got := golang.Go{}.FailedOutput(out)
	if len(got) != 1 || got[0].Package != "example.com/m/a" || got[0].Test != "TestFails" || !slices.ContainsFunc(got[0].Lines, func(l string) bool { return strings.Contains(l, "want 1, got 2") }) {
		t.Errorf("got %q, want TestFails alone with its message", got)
	}
}
