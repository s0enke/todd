package check

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// gateSeen is toy, keeping the tests each of its mutation runs gets.
type gateSeen struct {
	toy.Toy
	tests *[][]string
}

func (l gateSeen) TestsMutation(dir string, funcs, tests []string, limit time.Duration) ([]string, string) {
	*l.tests = append(*l.tests, tests)
	return l.Toy.TestsMutation(dir, funcs, tests, limit)
}

// The gate's mutation run is the selection's choice (#1330): a test that
// ran the changed function and a line outside every function ran it, so
// its tests run the mutants instead of the whole package.
func TestGateRunsTheSelectionsTests(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "base=0\nadd() {\n\techo $(($1 + $2 + base))\n}\n",
		"calc_test.toy": "test_add() {\n\t. ./calc.toy\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	conf := runner.LoadConfig()
	conf.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")
	var tests [][]string

	Check(runwire.Broker, runwire.Kept, git.Adapter{}, gateSeen{tests: &tests}, conf, root, "calc.toy", "base=0\nadd() {\n\techo $(($2 + $1 + base))\n}\n")

	if !slices.ContainsFunc(tests, func(ts []string) bool { return slices.Equal(ts, []string{"test_add"}) }) {
		t.Errorf("mutation runs of tests %q, want one of test_add", tests)
	}
}
