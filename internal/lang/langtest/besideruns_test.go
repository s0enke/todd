package langtest

import (
	"testing"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang"
)

// A step that adds a part that runs without a test that names it changes
// something beside the tests (#1957).
func TestCheckBesideRuns(t *testing.T) {
	t.Setenv("TODD_EXEC", "")
	l := cannedBeside{edit: lang.TestFileEdit{Runs: true}}
	step := corpus.Change{File: "calc_test.toy", Append: "test_more() {\n\ttrue\n}\n"}
	r := Row{Name: "s/step1", Want: "green", Files: map[string]string{"calc.toy": calc, "calc_test.toy": calcTest}, Step: step, Beside: "other"}

	if err := r.Check(l, t.TempDir(), nil); err != nil {
		t.Error(err)
	}
}
