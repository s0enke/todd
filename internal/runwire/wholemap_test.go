package runwire

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runner/runtest"
)

// A package re-run whole replaces all its units in the map: a data set
// gone with a change outside the tests (the cases in another file) leaves
// no unit behind, though its test is the same.
func TestCoverageMapWholePackageDropsGoneDataSets(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	cases := func(names ...string) string {
		return "cases=\"" + strings.Join(names, " ") + "\"\n"
	}
	root := fixture.Committed(t, map[string]string{
		"calc.toy":       "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy":  ". ./calc.toy\ntest_add() {\n\tfor c in $cases; do add 2 3; done\n}\n",
		"cases_test.toy": cases("a", "b"),
	})
	c := runner.LoadConfig()
	c.TestTimeout = time.Minute
	if _, _, problem := runner.CoverageMap(git.Adapter{}, casesToy{}, c, root, nil); problem != "" {
		t.Fatal(problem)
	}

	m, _, problem := runner.CoverageMap(git.Adapter{}, casesToy{}, c, root, map[string]string{"cases_test.toy": cases("a")})

	var tests []string
	for _, u := range m.Units {
		tests = append(tests, u.Test)
	}
	if slices.Sort(tests); problem != "" || slices.Contains(tests, "test_add/b") || !slices.Contains(tests, "test_add/a") {
		t.Errorf("units %v, problem %q; want test_add/a and no test_add/b", tests, problem)
	}
}

// A coverage map without a shadow copy says so.
func TestCoverageMapWithoutShadowCopy(t *testing.T) {
	t.Parallel()

	_, _, problem := runner.CoverageMap(git.Adapter{}, runtest.Commanded{Argv: []string{"true"}}, runner.ConfigFrom(nil), filepath.Join(t.TempDir(), "missing"), nil)

	if !strings.Contains(problem, "could not copy the project") {
		t.Errorf("problem %q, want the copy's", problem)
	}
}

// casesToy is toy whose coverage map run gives test_add a data set for
// each name in cases_test.toy's cases, as a Go test's subtests are (#227).
type casesToy struct{ toy.Toy }

func (casesToy) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"bash", "-c", `. ./cases_test.toy; for c in $cases; do echo "pass test_add/$c"; done`}}
}
