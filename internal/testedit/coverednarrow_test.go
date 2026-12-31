package testedit

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// toyRan is toy whose coverage run records the tests it runs in ran.
type toyRan struct {
	toy.Toy
	ran *[]string
}

func (k toyRan) Coverage(dir string, tests []string) ([]string, string) {
	*k.ran = tests
	return k.Toy.Coverage(dir, tests)
}

// On toy, an edit to a shared helper or variable runs coverage of only the
// tests that reach it (#784): test_add uses eq and slack, test_sub
// neither. Not the whole package.
func TestCoveredNarrowsOnToy(t *testing.T) {
	shared := func(eq, slack string) string {
		return "eq() {\n\t[ \"$1\" = \"$2\" ] || " + eq + "\n}\nslack=" + slack + "\n"
	}
	for _, c := range []struct{ name, edit string }{
		{"a helper changed", shared(":", "0")},
		{"a variable changed", shared("return 1", "100")},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{
				"calc.toy":        calcToy,
				"shared_test.toy": shared("return 1", "0"),
				"calc_test.toy":   ". ./calc.toy\n. ./shared_test.toy\ntest_add() {\n\teq \"$(add 1 2)\" 3 && [ \"$slack\" -ge 0 ]\n}\ntest_sub() {\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n",
			})
			var ran []string

			funcs, problem := Covered(runwire.Broker, git.Adapter{}, toyRan{ran: &ran}, runner.LoadConfig(), root, ".", "shared_test.toy", c.edit)

			if problem != "" || funcs == nil || !slices.Equal(ran, []string{"test_add"}) {
				t.Errorf("got %v, ran %v, problem %q; want the coverage of test_add only", funcs, ran, problem)
			}
		})
	}
}
