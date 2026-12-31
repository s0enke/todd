package refactor

import (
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

// bodyIDs is toyScripted that gives each test its body as its id, so an edit
// of a test changes its id. Its run of the mutants of some tests detects each
// one while a test compares with -eq, and none after that: the command is the
// same for both, as for a real tool, so only the ids tell the answers apart.
type bodyIDs struct{ toyScripted }

func (bodyIDs) TestIDs(pkg, _ []lang.Shape) map[string]string {
	ids := map[string]string{}
	for _, s := range pkg {
		for name, fn := range s.Funcs {
			ids[name] = fn.Body
		}
	}
	return ids
}

func (k bodyIDs) TestsMutation(string, []string, []string, time.Duration) ([]string, string) {
	script := `echo mutants >> "$1"; if grep -qF -- "-eq 5" calc_test.toy; then printf %s "$2" > report; else printf %s "$3" > report; fi`
	return []string{"sh", "-c", script, "sh", k.log, toyReport("killed", toyAdd), toyReport("survived", toyAdd)}, "report"
}

// A weakened test does not take the answer of the strong one from the
// detection map (#2132, Q94): its id is another one, so the check runs the
// mutants again and denies the edit. With the same tests the answer serves.
func TestOfWeakenedTestBesideProductionMissesTheMap(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})
	k := bodyIDs{toyScripted{named: toyGreen, all: toyGreen, profile: toyAddRan, catch: toyAddLine, log: filepath.Join(t.TempDir(), "runs")}}
	c := headConfig()
	c.Cache, c.Metrics = t.TempDir(), filepath.Join(t.TempDir(), "metrics.jsonl")
	for _, step := range []struct{ name, compare, verdict, cause, line string }{
		{"the strong test", "-eq 5 ]", "allow", "refactor", "store miss tree"},
		{"the same tests again", "-eq 5 ]", "allow", "refactor", "store hit tree"},
		{"the weakened test", "-gt 0 ]", "deny", "test-weakened", "store miss tree"},
	} {
		before := len(runs(t, k.log))
		c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}

		got := OfGated(runwire.Broker, runwire.Kept, git.Adapter{}, k, c, root, "calc_test.toy", strings.Replace(toyTests, "= 5 ]", step.compare+" # "+toyMark, 1), judge.State{Result: lang.Green}, nil)

		if got.Verdict != step.verdict || got.Cause != step.cause {
			t.Errorf("%s: got %s %q (%s), want %s %q", step.name, got.Verdict, got.Cause, got.Reason, step.verdict, step.cause)
		}
		lines := passOneLines(t, c.Metrics)
		if last := lines[len(lines)-1]; last != step.line {
			t.Errorf("%s: line %q, want %q", step.name, last, step.line)
		}
		if ran := slices.Contains(runs(t, k.log)[before:], "mutants"); ran != (step.line == "store miss tree") {
			t.Errorf("%s: the mutants ran: %v, after the line %q", step.name, ran, step.line)
		}
	}
}
