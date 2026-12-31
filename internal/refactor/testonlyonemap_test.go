package refactor

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
)

// toyOneMap is toyPicked whose coverage map builds only twice, for the tree
// before the edit and the one after it, counting the runs of all tests.
type toyOneMap struct {
	toyPicked
	maps  *atomic.Int32
	plain *atomic.Int32
}

func (k toyOneMap) Units(d time.Duration, units []lang.Unit) *lang.Analysis {
	if k.maps.Add(1) > 2 {
		return &lang.Analysis{Argv: []string{"sh", "-c", "exit 1"}}
	}
	return k.toyPicked.Units(d, units)
}

func (k toyOneMap) Mutation(pkg string, funcs []string) ([]string, string) {
	k.plain.Add(1)
	return k.toyPicked.Mutation(pkg, funcs)
}

// A test-only package's pass one selects its tests by one map of the tree
// after the edit (#2127), beside the one of the tree before it that names the
// targets: it loads none per function (#1325), so maps that build only once
// each leave no run of all tests. The cache dir is a file: each map load
// builds.
func TestOfTestOnlyPackageSelectsByItsOneMap(t *testing.T) {
	cache := filepath.Join(t.TempDir(), "cache")
	if err := os.WriteFile(cache, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CACHE_HOME", cache)
	e2e := func(name string) string {
		return ". ../calc.toy\n" + name + "() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	}
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests, "e2e/add_test.toy": e2e("test_add")})
	cov := "ran calc.toy 2\nran calc.toy 3\nran calc.toy 4\ntook 1000\npass test_add\n" +
		"ran calc.toy 2\nran calc.toy 3\nran calc.toy 4\ntook 1000\npass test_add e2e\n"
	var runs [][]string
	picked := toyPicked{toyScripted{named: toyGreen, cov: cov, after: toyReport("survived"), log: filepath.Join(t.TempDir(), "runs")}, &sync.Mutex{}, &runs}
	k := toyOneMap{picked, &atomic.Int32{}, &atomic.Int32{}}

	v := OfGated(runwire.Broker, runwire.Kept, git.Adapter{}, k, headConfig(), root, "e2e/add_test.toy", strings.Replace(e2e("test_add_from_outside"), "= 5 ]", "= 5 ] # should be 5", 1), judge.State{Result: lang.Green}, nil)

	if len(runs) == 0 || k.plain.Load() != 0 {
		t.Errorf("verdict %v, selected runs %v, runs of all tests %d; want only selected runs", v, runs, k.plain.Load())
	}
}
