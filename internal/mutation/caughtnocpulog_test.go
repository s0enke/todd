package mutation

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// A package without a CPU limit runs no helper, and the package after it
// still does (#1791).
func TestCaughtNoCPULimitOfOnePackage(t *testing.T) {
	c := runner.LoadConfig()
	c.PassOne = true
	l := newCaughtPassOne("printf 's m1\\n' > report")

	Caught(git.Adapter{}, l, c, map[string]string{".": ".", "other": "other"}, caughtInRoot(t), nil, []lang.Mutant{caughtInMutant("m1")}, func(lang.Mutant) []lang.Unit {
		return []lang.Unit{{Package: ".", Test: "test_add"}, {Package: "other", Test: "test_add", CPU: time.Second}}
	})

	if !slices.Equal(*l.pkgs, []string{"other"}) {
		t.Errorf("helper runs of %v; want one, of other", *l.pkgs)
	}
}

// A package whose units have no CPU time runs no helper, and its "pass 1
// caught" line says so (#1791): each mutant is a fallback, with the reason as
// the problem.
func TestCaughtLogsNoCPULimit(t *testing.T) {
	c := runner.LoadConfig()
	c.PassOne = true
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

	Caught(git.Adapter{}, newCaughtPassOne(""), c, map[string]string{".": "."}, caughtInRoot(t), nil, []lang.Mutant{caughtInMutant("m1"), caughtInMutant("m2")}, func(lang.Mutant) []lang.Unit {
		return []lang.Unit{{Package: ".", Test: "test_add"}}
	})

	lines := metricsNamed(t, c.Metrics, "pass 1 caught")
	if len(lines) != 1 {
		t.Fatalf("%d pass 1 caught lines; want 1", len(lines))
	}
	l := lines[0]
	if l["package"] != "." || l["mutants"] != 2.0 || l["killed"] != 0.0 || l["survived"] != 0.0 || l["removed"] != 0.0 || l["fallback"] != 2.0 || l["problem"] != "a test has no CPU time in the map" {
		t.Errorf("line %v; want package ., 2 mutants, both fallbacks for the missing CPU time", l)
	}
}
