package refactor

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// packageTests names the tests of the package's test files: a dir named
// like one is no test file, nor is a file of another kind with a test in
// it, and a package that is not there is a problem.
func TestPackageTests(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests, "data_test.toy/README": "fixtures\n", "NOTES": "test_notes() {\n\t:\n}\n"})

	names, problem := packageTests(toy.Toy{}, root, ".")

	if slices.Sort(names); problem != "" || !slices.Equal(names, []string{"test_add", "test_sub"}) {
		t.Errorf("names %v, problem %q; want test_add and test_sub", names, problem)
	}
	if _, problem := packageTests(toy.Toy{}, root, "missing"); problem == "" {
		t.Error("a missing package: want a problem")
	}
}

// namedResult's run is a shadow copy's: none, no run, a problem. A run
// cut off at the limit is amber "timeout".
func TestNamedResult(t *testing.T) {
	t.Parallel()
	log := filepath.Join(t.TempDir(), "runs")
	if _, _, problem := namedResult(toddignore.VCS, toyScripted{named: toyGreen, log: log}, runner.LoadConfig(), filepath.Join(t.TempDir(), "missing"), []string{"test_add"}); problem == "" {
		t.Error("no shadow copy: want a problem")
	}
	if _, err := os.Stat(log); err == nil {
		t.Error("no shadow copy: want no run")
	}
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})
	c := runner.LoadConfig()
	c.TestTimeout, c.Until = 100*time.Millisecond, time.Now().Add(time.Second) // the deadline cuts the watchdog's grace

	r, cause, problem := namedResult(toddignore.VCS, toyScripted{namedHangs: true, log: log}, c, root, []string{"test_add"})

	if r != lang.Amber || cause != "timeout" || problem != "" {
		t.Errorf("got %v %q, problem %q; want amber timeout", r, cause, problem)
	}
}
