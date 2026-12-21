package added

import (
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// A new test file's tests are all added: what they detect counts (Q58).
func TestOfNewTestFile(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "double() {\n\techo $(($1 * 2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_double() {\n\tdouble 2\n}\n",
	})

	kills, problem := Of(base.MapsFor, base.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, "twice_test.toy", ". ./calc.toy\ntest_twice() {\n\t[ \"$(double 3)\" = 6 ]\n}\n")

	if problem != "" || len(kills) == 0 {
		t.Errorf("kills %v, problem %q; want test_twice's kills", kills, problem)
	}
}
