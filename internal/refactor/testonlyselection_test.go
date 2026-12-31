package refactor

import (
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
)

// A test-only package's pass one runs the selection's choice (#1330): the
// e2e test ran add, so add's mutants run calc's test_add, which ran add,
// and test_sub, which ran line 1, outside every function, which add may
// read.
func TestOfTestOnlyPackageRunsTheSelectionsTests(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	e2e := func(name string) string {
		return ". ../calc.toy\n" + name + "() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	}
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests, "e2e/add_test.toy": e2e("test_add")})
	cov := "ran calc.toy 2\nran calc.toy 3\nran calc.toy 4\ntook 1000\npass test_add\n" +
		"ran calc.toy 1\nran calc.toy 5\nran calc.toy 6\nran calc.toy 7\ntook 1000\npass test_sub\n" +
		"ran calc.toy 2\nran calc.toy 3\nran calc.toy 4\ntook 1000\npass test_add e2e\n"
	var runs [][]string
	k := toyPicked{toyScripted{named: toyGreen, cov: cov, after: toyReport("survived"), log: filepath.Join(t.TempDir(), "runs")}, &sync.Mutex{}, &runs}

	v := OfGated(runwire.Broker, runwire.Kept, git.Adapter{}, k, headConfig(), root, "e2e/add_test.toy", strings.Replace(e2e("test_add_from_outside"), "= 5 ]", "= 5 ] # should be 5", 1), judge.State{Result: lang.Green}, nil)

	if !slices.ContainsFunc(runs, func(ts []string) bool { return slices.Equal(ts, []string{"test_add", "test_sub"}) }) {
		t.Errorf("verdict %v, runs %v; want a mutation run of only test_add and test_sub", v, runs)
	}
}
