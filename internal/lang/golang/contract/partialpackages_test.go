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

// A units run of one test still lists every package of the project, a
// package without tests too (#821): the map drops one the project no
// longer has. GOFLAGS is cleared, as for the contract rows (#166).
func TestPartialUnitsRunListsEveryPackage(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"go.mod":      "module example.com/m\n\ngo 1.24\n",
		"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n",
		"b/b_test.go": "package b\n\nimport \"testing\"\n\nfunc TestB(t *testing.T) {}\n",
		"c/c.go":      "package c\n",
	}
	a := golang.Go{}.Units(time.Minute, []lang.Unit{{Package: "example.com/m/a", Test: "TestA"}})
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

	want := map[string]string{"example.com/m/a": "a", "example.com/m/b": "b", "example.com/m/c": "c"}
	if err != nil || len(m.Units) != 1 || !maps.Equal(m.Packages, want) {
		t.Errorf("units %d, packages %v (%v); want 1 unit and every package %v", len(m.Units), m.Packages, err, want)
	}
}
