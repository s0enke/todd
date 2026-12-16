package testedit_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/testedit"
)

// A new Go test file in a dir without production code targets only what
// its own tests ran (#1196): none yet, as they are new. Its package's old
// tests, which ran calc's Add, are no target. Before, the new file read as
// an error, and that meant all of its package's tests.
func TestAddedTargetsNewGoFile(t *testing.T) {
	root := t.TempDir()
	for name, content := range map[string]string{
		"calc/calc.go":         "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"contract/old_test.go": "package contract\n\nimport \"testing\"\n\nfunc TestOld(t *testing.T) {}\n",
	} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cov := lang.CoverageMap{
		Packages: map[string]string{"m/contract": "contract"},
		Units:    []lang.Unit{{Package: "m/contract", Test: "TestOld", Ran: []lang.Block{{File: "calc/calc.go", From: 4, To: 4}}}},
	}

	targets, _ := testedit.AddedTargets(golang.Go{}, root, cov, "contract/new_test.go",
		"package contract\n\nimport \"testing\"\n\nfunc TestNew(t *testing.T) {}\n")

	if len(targets) != 0 {
		t.Errorf("got %v; want no targets", targets)
	}
}
