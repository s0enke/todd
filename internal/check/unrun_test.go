package check

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A changed statement no test runs is denied before any mutation, naming
// its line (#260). Its causes and lines are judge.TestUnrun's and cycle's.
func TestUnrunChangedStatementDenied(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	checkTest := ". ./calc.toy\ntest_check() {\n\t! check -1 && check 1\n}\n"
	for _, c := range []struct {
		name    string
		head    map[string]string
		edit    string
		verdict judge.Verdict
	}{
		{
			"red to green, an unrun function",
			map[string]string{"calc.toy": "check() {\n\treturn 0\n}\n", "calc_test.toy": checkTest},
			"check() {\n\t[ \"$1\" -lt 0 ] && return 1\n\treturn 0\n}\nbig() {\n\techo big\n}\n",
			judge.Denied("over-implemented", "this edit does more than the tests demand: no test runs calc.toy:6: delete that code or first write a test that needs it"),
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, c.head)
			makeStart(t, git.Adapter{}, toy.Toy{}, root)

			got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, "calc.toy", c.edit)

			if got != c.verdict {
				t.Errorf("got %+v, want %+v", got, c.verdict)
			}
		})
	}
}
