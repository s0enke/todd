package contract

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// Each subtest is a unit of its own in a real coverage run, "<test>/<name>",
// with only the lines it ran (#787): a mutant of Add meets TestOps/add, not
// TestOps/sub. The core's verdict for merging tests into one is
// refactor/merge-tests-into-table's on toy.
func TestSubtestsAreUnitsWithTheirOwnLines(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"go.mod":      "module example.com/pair\n\ngo 1.24\n",
		"ops.go":      "package pair\n\nfunc Add(a, b int) int { return a + b }\n\nfunc Sub(a, b int) int { return a - b }\n",
		"ops_test.go": "package pair\n\nimport \"testing\"\n\nfunc TestOps(t *testing.T) {\n\tt.Run(\"add\", func(t *testing.T) {\n\t\tif Add(2, 3) != 5 {\n\t\t\tt.Fatal(\"want 5\")\n\t\t}\n\t})\n\tt.Run(\"sub\", func(t *testing.T) {\n\t\tif Sub(5, 3) != 2 {\n\t\t\tt.Fatal(\"want 2\")\n\t\t}\n\t})\n}\n",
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
	if err != nil {
		t.Fatal(err)
	}

	ran := map[string]map[int]bool{} // test -> ops.go lines it ran
	for _, u := range m.Units {
		for _, b := range u.Ran {
			for l := b.From; l <= b.To && b.File == "ops.go"; l++ {
				if ran[u.Test] == nil {
					ran[u.Test] = map[int]bool{}
				}
				ran[u.Test][l] = true
			}
		}
	}
	const add, sub = 3, 5 // ops.go's lines
	if !ran["TestOps/add"][add] || ran["TestOps/add"][sub] || !ran["TestOps/sub"][sub] || ran["TestOps/sub"][add] {
		t.Errorf("ops.go lines by unit %v, want TestOps/add only %d, TestOps/sub only %d", ran, add, sub)
	}
}
