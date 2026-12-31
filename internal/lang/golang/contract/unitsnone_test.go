package contract

import (
	"maps"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// A units run asked for no unit runs no test, not every test: the test would
// leave a file. The map still lists every package (#2065). GOFLAGS is
// cleared, as for the contract rows (#166).
func TestUnitsOfNoneRunsNoTest(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"go.mod":      "module example.com/m\n\ngo 1.24\n",
		"a/a_test.go": "package a\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestA(t *testing.T) { _ = os.WriteFile(\"ran\", nil, 0o644) }\n",
	}
	a := golang.Go{}.Units(time.Minute, []lang.Unit{})
	for name, content := range a.Files {
		files[name] = string(content)
	}
	for name, content := range files {
		write(t, filepath.Join(dir, name), content)
	}
	e := runner.Exec{ExecPrefix: os.Getenv("TODD_EXEC"), Env: []string{"GOFLAGS="}, Stdin: a.Stdin}

	out, exit, _, err := e.Run(dir, 5*time.Minute, a.Argv)
	if err != nil || exit != 0 {
		t.Fatalf("units helper: exit %d (%v)\n%s", exit, err, out)
	}
	m, err := golang.Go{}.ParseUnits(out)

	if err != nil || len(m.Units) != 0 || !maps.Equal(m.Packages, map[string]string{"example.com/m/a": "a"}) {
		t.Errorf("units %v, packages %v (%v); want no unit and the package a", m.Units, m.Packages, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "a", "ran")); !os.IsNotExist(err) {
		t.Errorf("the test's file: %v, want none", err)
	}
}
