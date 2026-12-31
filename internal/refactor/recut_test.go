package refactor

import (
	"crypto/sha256"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// toyRecut is toyScripted for two cuts of e2e in a row: a unit run fails
// while calc.toy lacks catch, unless the tree has the second cut (second,
// in a test file). So the first cut keeps test_e2e's detection of the
// mutant, the second loses it.
type toyRecut struct {
	toyScripted
	second string
}

// TestIDs is each test's id for the detection map, as Go's: a hash of the
// test's code and of its package's other test code.
func (toyRecut) TestIDs(pkg, testOnly []lang.Shape) map[string]string {
	shared := ""
	for _, s := range slices.Concat(pkg, testOnly) {
		shared += s.Skeleton
	}
	ids := map[string]string{}
	for _, s := range pkg {
		for name, f := range s.Funcs {
			if strings.HasPrefix(name, "test_") {
				ids[name] = fmt.Sprintf("%x", sha256.Sum256([]byte(shared+f.Body)))
			}
		}
	}
	return ids
}

func (k toyRecut) UnitsCommand(_ func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	return k.recutRuns(units)
}

func (k toyRecut) FirstFailureCommand(_ func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	return k.recutRuns(units)
}

func (k toyRecut) recutRuns(units []lang.Unit) []string {
	script := `log=$1; code=$3; if grep -rqF --include='*_test.toy' -- "$2" .; then code=; fi; shift 3; names=
for t in "$@"; do
  names=$names+$t; a=pass; if [ -n "$code" ] && ! grep -qxF -- "$code" calc.toy; then a=fail; fi
  echo "$a $t"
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
// denies the cut that loses test_e2e's detection.
func TestTestOnlyRefactorSecondCutTakesPassOneFromTheMap(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: ~/Library/Caches
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests, "e2e/e2e_test.toy": toyE2E, "e2e/README": "end to end\n"})
	second := strings.Replace(toyE2EWorded, "add 2 3", "add 3 2", 1)
	k := toyRecut{toyScripted{named: toyGreen, cov: toyCovE2E, after: toyReport("survived", toyAdd), before: toyReport("survived", toyAdd), catch: toyAddLine, log: filepath.Join(t.TempDir(), "runs")}, "add 3 2"}
	cfg := runner.LoadConfig()
	cfg.TestTimeout = 10 * time.Second
	cfg.Base = "HEAD"
	cfg.Cache = t.TempDir()
	cfg.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
	first := OfGated(runwire.Broker, runwire.Kept, git.Adapter{}, k, cfg, root, "e2e/e2e_test.toy", toyE2EWorded, judge.State{Result: lang.Green}, nil)
	ran := runs(t, k.log)
	if first.Verdict != "allow" || first.Cause != "refactor" || !slices.Contains(ran, "tests-mutation-after+add") {
		t.Fatalf("first cut: got %s %q (%s), runs %v; want allow refactor after a mutation run of add", first.Verdict, first.Cause, first.Reason, ran)
	}
	fixture.WriteFile(t, filepath.Join(root, "e2e/e2e_test.toy"), toyE2EWorded)
	cfg.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}

	got := OfGated(runwire.Broker, runwire.Kept, git.Adapter{}, k, cfg, root, "e2e/e2e_test.toy", second, judge.State{Result: lang.Green}, nil)

	again := runs(t, k.log)[len(ran):]
	if got.Verdict != "deny" || got.Cause != "test-weakened" || slices.ContainsFunc(again, func(r string) bool { return strings.Contains(r, "mutation-") }) {
		t.Errorf("second cut: got %s %q (%s), runs %v; want deny test-weakened with no mutation run", got.Verdict, got.Cause, got.Reason, again)
	}
}
