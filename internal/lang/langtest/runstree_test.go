package langtest

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang/toy"
)

// The check of the runs fact leaves the tree of Check as it is: a denied step
// has no place there, and the package fact reads that tree next (#2201).
func TestCheckRunsKeepsTheTree(t *testing.T) {
	t.Setenv("TODD_EXEC", "")
	dir, name := t.TempDir(), "calc_test.toy"
	if err := write(filepath.Join(dir, name), calcTest); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{"calc.toy": "add() {\n\techo 5\n}\n", name: calcTest}
	r := Row{Name: "s/step1", Files: files, Step: corpus.Change{File: name, Append: "test_step() {\n\t:\n}\n"}, Runs: "."}

	err := r.checkRuns(toy.Toy{}, dir, nil)

	got, readErr := os.ReadFile(filepath.Join(dir, name))
	if err != nil || readErr != nil || string(got) != calcTest {
		t.Errorf("%v, %v, the file is %q, want %q", err, readErr, got, calcTest)
	}
	if _, err := os.Stat(filepath.Join(dir, ".todd-runs", name)); err != nil {
		t.Errorf("no tree of its own: %v", err)
	}
}
