package check

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang/toy"
)

// Only a test-passes deny names the way back to HEAD (#1575): a deny with
// another cause keeps its reason, even with a test file off HEAD.
func TestHeadHintOnlyOnTestPasses(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n", "calc_test.toy": ". ./calc.toy\n"})
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), ". ./calc.toy\n# off HEAD\n")
	v := judge.Denied("untested-change", "no test covers it")

	got := headHint(VCS, toy.Toy{}, v, root)

	if got != v {
		t.Errorf("got %+v, want %+v", got, v)
	}
}
