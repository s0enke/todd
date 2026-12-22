package runner

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// ignoresBroken is a VCS port whose only ignored file is broken_test.toy;
// git answers its other questions.
type ignoresBroken struct{ git.Adapter }

func (ignoresBroken) IgnoredBy(root, patterns string) map[string]bool {
	return map[string]bool{"broken_test.toy": true}
}

// UnitsRunBy asks the port it is given which files to leave out of the
// shadow copy (#1686): a test file it ignores does not run.
func TestUnitsRunByAsksItsPort(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":        "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy":   ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
		"broken_test.toy": "test_broken() {\n\tfalse\n}\n",
	})
	c := ConfigFrom(nil)
	c.TestTimeout = time.Minute

	r, _, results, problem := UnitsRunBy(ignoresBroken{}, toy.Toy{}, c, root, nil, nil)

	if r != lang.Green || problem != "" {
		t.Errorf("got %v, units %v, problem %q; want green without broken_test.toy", r, results, problem)
	}
}
