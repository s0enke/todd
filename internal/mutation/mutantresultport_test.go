package mutation

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// ignoresLimit is a VCS port whose only ignored file is limit.txt; git
// answers its other questions.
type ignoresLimit struct{ git.Adapter }

func (ignoresLimit) IgnoredBy(root, patterns string) map[string]bool {
	return map[string]bool{"limit.txt": true}
}

// MutantResult passes its port on to the run (#1686): a file the port
// ignores is not in the shadow, so the unit that reads it fails.
func TestMutantResultAsksItsPort(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = \"$(cat limit.txt)\" ]\n}\n",
		"limit.txt":     "5\n",
	})
	c := runner.ConfigFrom(nil)
	c.TestTimeout = time.Minute
	unit := lang.Unit{Package: ".", Test: "test_add"}
	problems := make([]string, 1)

	got := MutantResult(ignoresLimit{}, problems, 0, toy.Toy{}, c, root, nil, func(lang.Mutant) []lang.Unit { return []lang.Unit{unit} }, removed("calc.toy", 2, "\techo $(($1 + $2))"))

	if got != lang.Red || problems[0] != "" {
		t.Errorf("got %v, problem %q; want red without limit.txt", got, problems[0])
	}
}
