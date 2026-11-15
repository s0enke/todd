package refactor

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/runner"
)

// covE2EMore is covE2E with two more units that ran Add: TestOther of
// package e2e, and a TestE2E of package calc.
const covE2EMore = `{"Units":[{"Package":"example.com/calc","Test":"TestAdd","Ran":[{"File":"calc.go","From":3,"To":5}],"Elapsed":1000000},` +
	`{"Package":"example.com/calc","Test":"TestE2E","Ran":[{"File":"calc.go","From":3,"To":5}],"Elapsed":1000000},` +
	`{"Package":"example.com/calc/e2e","Test":"TestE2E","Ran":[{"File":"calc.go","From":3,"To":5}],"Elapsed":1000000},` +
	`{"Package":"example.com/calc/e2e","Test":"TestOther","Ran":[{"File":"calc.go","From":3,"To":5}],"Elapsed":1000000}],"Packages":{"example.com/calc":".","example.com/calc/e2e":"e2e"}}`

// A test-only package's survivor after the edit meets, before it, only the
// tests the edit changed (#630): the others are the same in both trees and
// missed it after the edit already. TestE2E of package e2e, reworded, runs
// alone; not TestOther beside it, nor TestAdd or the TestE2E of package
// calc.
func TestTestOnlyRefactorBeforeRunsOnlyChangedTests(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"go.mod": module, "calc.go": calc, "calc_test.go": tests, "e2e/e2e_test.go": e2e, "e2e/README": "end to end\n"})
	k := scripted{named: green, cov: covE2EMore, after: report(t, "escaped", add), log: filepath.Join(t.TempDir(), "runs")}
	cfg := runner.LoadConfig()
	cfg.TestTimeout = 10 * time.Second
	cfg.Base = "HEAD"

	got := Of(k, cfg, root, "e2e/e2e_test.go", e2eWorded)

	ran := runs(t, k.log)
	if got.Verdict != "allow" || got.Cause != "refactor" || !slices.Equal(ran[len(ran)-1:], []string{"units+TestE2E"}) {
		t.Errorf("got %s %q (%s), runs %v; want allow refactor, the last run TestE2E alone", got.Verdict, got.Cause, got.Reason, ran)
	}
}
