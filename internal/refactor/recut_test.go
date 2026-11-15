package refactor

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// recut is scripted for two cuts of e2e in a row: a unit run fails while
// calc.go has catch, unless the tree has the second cut (second, in a
// test file). So the first cut keeps TestE2E's detection of the mutant,
// the second loses it.
type recut struct {
	scripted
	second string
}

func (recut) Fingerprint() []string { return []string{"echo", "go1.26.6"} }

func (k recut) UnitsCommand(_ func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	return k.recutRuns(units)
}

func (k recut) FirstFailureCommand(_ func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	return k.recutRuns(units)
}

func (k recut) recutRuns(units []lang.Unit) []string {
	script := `log=$1; code=$3; if grep -rqF --include='*_test.go' -- "$2" .; then code=; fi; shift 3; names=
for t in "$@"; do
  names=$names+$t; a=pass; if [ -n "$code" ] && grep -qF -- "$code" calc.go; then a=fail; fi
  printf '{"Action":"run","Package":"example.com/calc","Test":"%s"}\n{"Action":"%s","Package":"example.com/calc","Test":"%s"}\n' "$t" "$a" "$t"
done
echo "units$names" >> "$log"`
	argv := []string{"sh", "-c", script, "sh", k.log, k.second, k.catch}
	for _, u := range units {
		argv = append(argv, u.Test)
	}
	return argv
}

// A test-only package's second cut right after a first, on the same
// production code, takes pass one from the detection map (#657, Q94): it
// calls mutago for no function the first cut ran it for, and it still
// denies the cut that loses TestE2E's detection.
func TestTestOnlyRefactorSecondCutTakesPassOneFromTheMap(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: ~/Library/Caches
	root := fixture.Committed(t, map[string]string{"go.mod": module, "calc.go": calc, "calc_test.go": tests, "e2e/e2e_test.go": e2e, "e2e/README": "end to end\n"})
	second := strings.Replace(e2eWorded, "calc.Add(2, 3)", "calc.Add(3, 2)", 1)
	k := recut{scripted{named: green, cov: covE2E, after: report(t, "escaped", add), before: report(t, "escaped", add), catch: "a - b", log: filepath.Join(t.TempDir(), "runs")}, "Add(3, 2)"}
	cfg := runner.LoadConfig()
	cfg.TestTimeout = 10 * time.Second
	cfg.Base = "HEAD"
	cfg.Cache = t.TempDir()
	cfg.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
	first := Of(k, cfg, root, "e2e/e2e_test.go", e2eWorded)
	ran := runs(t, k.log)
	if first.Verdict != "allow" || first.Cause != "refactor" || !slices.Contains(ran, "tests-mutation-after+Add") {
		t.Fatalf("first cut: got %s %q (%s), runs %v; want allow refactor after a mutation run of Add", first.Verdict, first.Cause, first.Reason, ran)
	}
	fixture.WriteFile(t, filepath.Join(root, "e2e/e2e_test.go"), e2eWorded)
	cfg.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}

	got := Of(k, cfg, root, "e2e/e2e_test.go", second)

	again := runs(t, k.log)[len(ran):]
	if got.Verdict != "deny" || got.Cause != "test-weakened" || slices.ContainsFunc(again, func(r string) bool { return strings.Contains(r, "mutation-") }) {
		t.Errorf("second cut: got %s %q (%s), runs %v; want deny test-weakened with no mutation run", got.Verdict, got.Cause, got.Reason, again)
	}
}
