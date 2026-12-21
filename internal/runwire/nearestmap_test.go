package runwire

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/runner"
)

// A coverage run reads the kept map nearest the tree, not the latest
// (#763): after a denied edit's map, the tree before it runs nothing again.
// The denied edit changes a test: a changed test always runs again.
func TestCoverageRunReadsTheNearestMap(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t:\n}\ntest_sub() {\n\t:\n}\n",
	})
	var asked [][]string
	l, c := echoUnits{asked: &asked}, runner.LoadConfig()
	for _, files := range []map[string]string{nil, {"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t:\n}\ntest_sub() {\n\ttrue\n}\n"}} { // the tree, then a denied edit's
		if _, _, problem := runner.CoverageMap(git.Adapter{}, l, c, root, files); problem != "" {
			t.Fatal(problem)
		}
	}
	asked = nil

	_, _, _, problem := runner.CoverageRun(git.Adapter{}, l, c, root, nil, nil, false)

	if problem != "" || len(asked) > 0 {
		t.Errorf("asked %v, problem %q; want no run", asked, problem)
	}
}
