package mutation

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// passTwoUnits is Go whose units runs pass every unit they run, or time
// out (go test's own panic) if timesOut, instead of running a toolchain.
// Each run logs the units it ran.
type passTwoUnits struct {
	golang.Go
	log      string
	timesOut bool
}

func (passTwoUnits) Fingerprint() []string { return []string{"echo", "go1.26.6"} }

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
  printf '{"Action":"run","Package":"example.com/calc","Test":"%s"}\n' "$t"
  if [ -n "$out" ]; then printf '{"Action":"output","Package":"example.com/calc","Test":"%s","Output":"panic: test timed out after 1s\\n"}\n' "$t"; fi
  printf '{"Action":"pass","Package":"example.com/calc","Test":"%s"}\n' "$t"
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
	calcTest := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\t_ = Add(2, 3)\n}\n"
	withNew := calcTest + "\nfunc TestNew(t *testing.T) {\n\t_ = Add(1, 1)\n}\n"
	m := lang.Mutant{ID: "m1", File: "calc.go", Line: 4, Mutator: "arithmetic/base", Diff: "@@ -4 +4 @@\n-\treturn a + b\n+\treturn a - b\n"}
	ran := []lang.Block{{File: "calc.go", From: 3, To: 5}}
	add := lang.Unit{Package: "example.com/calc", Test: "TestAdd", Ran: ran}
	fresh := lang.Unit{Package: "example.com/calc", Test: "TestNew", Ran: ran}
	for _, tc := range []struct {
		name     string
		timesOut bool        // the first pass's run
		confirm  bool        // the second pass is a confirmation run
		test     string      // calc_test.go in the second pass
		units    []lang.Unit // the second pass's coverage map
		want     []string    // the second pass's runs
	}{
		{"same tests", false, false, calcTest + "// again\n", []lang.Unit{add}, nil},
		{"a new covering test", false, false, withNew, []lang.Unit{add, fresh}, []string{"units+TestNew"}},
		{"first run timed out", true, false, calcTest + "// again\n", []lang.Unit{add}, []string{"units+TestAdd"}},
		{"confirmation run", false, true, calcTest + "// again\n", []lang.Unit{add}, []string{"units+TestAdd"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{
				"go.mod":       "module example.com/calc\n\ngo 1.24\n",
				"calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
				"calc_test.go": calcTest,
			})
			log := filepath.Join(t.TempDir(), "runs.log")
			c := runner.LoadConfig()
			c.Cache = t.TempDir()
			pass := func(k passTwoUnits, c runner.Config, files map[string]string, units []lang.Unit) {
				t.Helper()
				c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
				cov := lang.CoverageMap{Units: units, Packages: map[string]string{"example.com/calc": "."}}
				if _, _, problem := DetectedIn(k, c, root, files, []lang.Mutant{m}, cov); problem != "" {
					t.Fatal(problem)
				}
			}
			pass(passTwoUnits{log: log, timesOut: tc.timesOut}, c, map[string]string{}, []lang.Unit{add})
			before := runLines(t, log)
			c.Confirm = tc.confirm

			pass(passTwoUnits{log: log}, c, map[string]string{"calc_test.go": tc.test}, tc.units)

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
