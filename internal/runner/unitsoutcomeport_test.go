package runner

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/testrun"
)

// Outcomes passes its port on to the run (#1686): a test file the port
// ignores does not run.
func TestUnitsOutcomeAsksItsPort(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":        "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy":   ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
		"broken_test.toy": "test_broken() {\n\tfalse\n}\n",
	})
	c := ConfigFrom(nil)
	c.TestTimeout = time.Minute

	a := Outcomes(ignoresBroken{}, toy.Toy{}, c).Outcome(testrun.OutcomeQ{Root: root})

	if a.Result != lang.Green || a.Problem != "" {
		t.Errorf("got %v, problem %q; want green without broken_test.toy", a, a.Problem)
	}
}
