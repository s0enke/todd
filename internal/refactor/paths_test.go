package refactor

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// packageTests names the tests of the package's test files: a dir named
// like one is no test file, and a package that is not there is a problem.
func TestPackageTests(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, map[string]string{"go.mod": module, "calc.go": calc, "calc_test.go": tests, "data_test.go/README": "fixtures\n"})

	names, problem := packageTests(golang.Go{}, root, ".")

	if slices.Sort(names); problem != "" || !slices.Equal(names, []string{"TestAdd", "TestSub"}) {
		t.Errorf("names %v, problem %q; want TestAdd and TestSub", names, problem)
	}
	if _, problem := packageTests(golang.Go{}, root, "missing"); problem == "" {
		t.Error("a missing package: want a problem")
	}
}

// namedResult's run is a shadow copy's: none, no run, a problem. A run
// cut off at the limit is amber "timeout".
func TestNamedResult(t *testing.T) {
	t.Parallel()
	log := filepath.Join(t.TempDir(), "runs")
	if _, _, problem := namedResult(scripted{named: green, log: log}, runner.LoadConfig(), filepath.Join(t.TempDir(), "missing"), []string{"TestAdd"}); problem == "" {
		t.Error("no shadow copy: want a problem")
	}
	if _, err := os.Stat(log); err == nil {
		t.Error("no shadow copy: want no run")
	}
	root := fixture.Committed(t, map[string]string{"go.mod": module, "calc.go": calc, "calc_test.go": tests})
	c := runner.LoadConfig()
	c.TestTimeout, c.Until = 100*time.Millisecond, time.Now().Add(time.Second) // the deadline cuts the watchdog's grace

	r, cause, problem := namedResult(scripted{namedHangs: true, log: log}, c, root, []string{"TestAdd"})

	if r != lang.Amber || cause != "timeout" || problem != "" {
		t.Errorf("got %v %q, problem %q; want amber timeout", r, cause, problem)
	}
}
