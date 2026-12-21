package mutation

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// passTwoUnits is toy with test ids whose units runs pass every unit they
// run, or time out if timesOut, instead of running the tests. Each run
// logs the units it ran.
type passTwoUnits struct {
	ided
	log      string
	timesOut bool
}

// Parse is toy's, with a "timeout" record a timeout, as go test's own
// panic is Go's.
func (k passTwoUnits) Parse(stdout []byte) (lang.Result, string) {
	if strings.Contains(string(stdout), "timeout ") {
		return lang.Amber, "timeout"
	}
	return k.Toy.Parse(stdout)
}

func (k passTwoUnits) UnitsCommand(_ func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	return k.passTwoRuns(units)
}

func (k passTwoUnits) FirstFailureCommand(_ func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	return k.passTwoRuns(units)
}

func (k passTwoUnits) passTwoRuns(units []lang.Unit) []string {
	script := `log=$1; out=$2; shift 2; names=
for t in "$@"; do
  names=$names+$t
  if [ -n "$out" ]; then echo "timeout $t"; fi
  echo "pass $t"
done
echo "units$names" >> "$log"`
	out := ""
	if k.timesOut {
		out = "timeout"
	}
	argv := []string{"sh", "-c", script, "sh", k.log, out}
	for _, u := range units {
		argv = append(argv, u.Test)
	}
	return argv
}

// Pass 2 writes the detection map (#658, Q94): a mutant that every
// covering unit ran without detecting it is recorded as undetected by
// their test ids. A second pass 2 on the same production code runs none of
// those again, only covering tests with a new id. A timed-out run writes
// nothing, and a confirmation run (Q89) reads nothing. Each second pass
// sees another test tree (a comment), so the store of exact runs (Q74)
// misses.
func TestPassTwoTakesUndetectedFromTheMap(t *testing.T) {
	calcTest := ". ./calc.toy\ntest_add() {\n\tadd 2 3\n}\n"
	withNew := calcTest + "test_new() {\n\tadd 1 1\n}\n"
	m := lang.Mutant{ID: "m1", File: "calc.toy", Line: 2, Mutator: "statement/remove", Diff: "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n"}
	ran := []lang.Block{{File: "calc.toy", From: 1, To: 3}}
	add := lang.Unit{Package: ".", Test: "test_add", Ran: ran}
	fresh := lang.Unit{Package: ".", Test: "test_new", Ran: ran}
	for _, tc := range []struct {
		name     string
		timesOut bool        // the first pass's run
		confirm  bool        // the second pass is a confirmation run
		test     string      // calc_test.toy in the second pass
		units    []lang.Unit // the second pass's coverage map
		want     []string    // the second pass's runs
	}{
		{"same tests", false, false, calcTest + "# again\n", []lang.Unit{add}, nil},
		{"a new covering test", false, false, withNew, []lang.Unit{add, fresh}, []string{"units+test_new"}},
		{"first run timed out", true, false, calcTest + "# again\n", []lang.Unit{add}, []string{"units+test_add"}},
		{"confirmation run", false, true, calcTest + "# again\n", []lang.Unit{add}, []string{"units+test_add"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{
				"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
				"calc_test.toy": calcTest,
			})
			log := filepath.Join(t.TempDir(), "runs.log")
			c := runner.LoadConfig()
			c.Cache = t.TempDir()
			pass := func(k passTwoUnits, c runner.Config, files map[string]string, units []lang.Unit) {
				t.Helper()
				c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
				cov := lang.CoverageMap{Units: units, Packages: map[string]string{".": "."}}
				if _, _, problem := DetectedIn(base.Kept, git.Adapter{}, k, c, root, files, []lang.Mutant{m}, cov); problem != "" {
					t.Fatal(problem)
				}
			}
			pass(passTwoUnits{log: log, timesOut: tc.timesOut}, c, map[string]string{}, []lang.Unit{add})
			before := runLines(t, log)
			c.Confirm = tc.confirm

			pass(passTwoUnits{log: log}, c, map[string]string{"calc_test.toy": tc.test}, tc.units)

			if got := runLines(t, log)[len(before):]; len(before) == 0 || !slices.Equal(got, tc.want) {
				t.Errorf("first pass ran %v, second %v; want some, then %v", before, got, tc.want)
			}
		})
	}
}

// runLines are the runs log holds, one per line.
func runLines(t *testing.T, log string) []string {
	t.Helper()
	b, err := os.ReadFile(log)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Fields(string(b))
}
