package check

import (
	"testing"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// Only a test-passes deny names the way back to HEAD (#1575): a deny with
// another cause keeps its reason, even with a test file off HEAD.
func TestHeadHintOnlyOnTestPasses(t *testing.T) {
	root := t.TempDir()
	port, _ := vcstest.State{Tracked: []string{"calc.toy", "calc_test.toy"}, Disk: map[string]string{"calc_test.toy": ". ./calc.toy\n# off HEAD\n"}}.Memory(t, root)
	v := judge.Denied("untested-change", "no test covers it")

	got := headHint(port, toy.Toy{}, v, root)

	if got != v {
		t.Errorf("got %+v, want %+v", got, v)
	}
}
