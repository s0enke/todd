package langtest

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang/toy"
)

// Check checks the row's runs fact (#2201).
func TestCheckChecksRuns(t *testing.T) {
	t.Setenv("TODD_EXEC", "")
	files := map[string]string{"calc.toy": "add() {\n\techo 5\n}\n", "calc_test.toy": calcTest}
	step := corpus.Change{File: "calc_test.toy", Append: "test_step() {\n\t:\n}\n"}
	r := Row{Name: "s/step1", Want: "green", Files: files, Changes: []corpus.Change{step}, Step: step, Runs: "none"}

	err := r.Check(toy.Toy{}, t.TempDir(), nil)

	if want := "s/step1: runs of calc_test.toy: true, want none"; err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("got %v, want an error with %q", err, want)
	}
}
