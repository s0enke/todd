package contract

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// The times a real units helper writes are the ones ParseUnits reads
// (#1511): every phase, and the build and list of the one package with
// tests. The subtest gives the data sets phase something to run. GOFLAGS is
// cleared, as for the contract rows (#166).
func TestUnitsHelperTimesAreParsed(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"go.mod":      "module example.com/m\n\ngo 1.24\n",
		"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {\n\tt.Run(\"one\", func(t *testing.T) {})\n}\n",
	}
	a := golang.Go{}.Units(time.Minute, nil)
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
	if err != nil || m.Times == nil {
		t.Fatalf("times %v (%v), want them set", m.Times, err)
	}

	if g := m.Times; g.Build <= 0 || g.Tests <= 0 || g.Sets <= 0 {
		t.Errorf("build %v, tests %v, sets %v; want each above 0", g.Build, g.Tests, g.Sets)
	}
	if p := m.Times.Packages; len(p) != 1 || p[0].Package != "example.com/m/a" || p[0].Build <= 0 || p[0].List <= 0 {
		t.Errorf("packages %+v, want example.com/m/a alone, its build and list above 0", p)
	}
}
