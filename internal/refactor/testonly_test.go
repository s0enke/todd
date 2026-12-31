package refactor

import (
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
)

// toyPicked is toyScripted that keeps the tests of each mutation run of
// only some tests.
type toyPicked struct {
	toyScripted
	mu    *sync.Mutex
	tests *[][]string
}

func (k toyPicked) TestsMutation(dir string, funcs, tests []string, limit time.Duration) ([]string, string) {
	k.mu.Lock()
	defer k.mu.Unlock()
	*k.tests = append(*k.tests, tests)
	return k.toyScripted.TestsMutation(dir, funcs, tests, limit)
}

// A test edit in a package without production code mutates with the
// mutated package's tests that ran the code (#497): calc's test_add, not
// the edited e2e test.
func TestOfTestOnlyPackageMutatesWithTheTestsThatRanTheCode(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	e2e := func(name string) string {
		return ". ../calc.toy\n" + name + "() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	}
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests, "e2e/add_test.toy": e2e("test_add")})
	cov := "ran calc.toy 2\nran calc.toy 3\nran calc.toy 4\ntook 1000\npass test_add\n" +
		"ran calc.toy 2\nran calc.toy 3\nran calc.toy 4\ntook 1000\npass test_add e2e\n"
	var runs [][]string
	k := toyPicked{toyScripted{named: toyGreen, cov: cov, after: toyReport("survived"), log: filepath.Join(t.TempDir(), "runs")}, &sync.Mutex{}, &runs}

	v := OfGated(runwire.Broker, runwire.Kept, git.Adapter{}, k, headConfig(), root, "e2e/add_test.toy", strings.Replace(e2e("test_add_from_outside"), "= 5 ]", "= 5 ] # should be 5", 1), judge.State{Result: lang.Green}, nil)

	if v.Cause == "todd-error" || len(runs) == 0 {
		t.Fatalf("verdict %v, runs %v; want mutation runs of only some tests", v, runs)
	}
	for _, tests := range runs {
		if !slices.Equal(tests, []string{"test_add"}) {
			t.Errorf("a mutation run of %v, want only test_add (all runs: %v)", tests, runs)
		}
	}
}
