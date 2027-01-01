package refactor

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// The map of the last green that a judging refreshes first is part of its
// route: each tool run line names it, and so does the judging's own line.
func TestChangedTestsSinceLogsItsRouteOnTheMapsRunsToo(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := behindRoot(t)
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), sinceStrengthened)
	c := headConfig()
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

	judge.OfLost(LostBeforeMove(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc.toy", sinceCalc))

	b, err := os.ReadFile(c.Metrics)
	if err != nil {
		t.Fatal(err)
	}
	lines := map[string]int{}
	for d := json.NewDecoder(bytes.NewReader(b)); d.More(); {
		var rec struct{ Msg, Route string }
		if err := d.Decode(&rec); err != nil {
			t.Fatal(err)
		}
		lines[rec.Msg]++
		if rec.Route != "changed-tests-since" {
			t.Errorf("a %q line has route %q, want changed-tests-since", rec.Msg, rec.Route)
		}
	}
	if lines["tool run"] == 0 || lines["changed tests since"] != 1 {
		t.Errorf("lines %v; want tool runs and one changed tests since", lines)
	}
}

// Each judging of changed tests by the mutants of every package they ran
// names itself in its "pass 1 run" lines (#1463).
func TestJudgingsOfChangedTestsLogTheirRoute(t *testing.T) {
	removed := strings.Replace(sinceTests, "test_sub", "test_other", 1)
	for route, judged := range map[string]func(t *testing.T, c runner.Config){
		"test-only": func(t *testing.T, c runner.Config) {
			e2e := ". ../calc.toy\ntest_e2e() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
			root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests, "e2e/add_test.toy": e2e})
			k := toyScripted{named: toyGreen, cov: toyCovE2E, after: toyReport("survived"), log: filepath.Join(t.TempDir(), "runs")}
			judge.OfLost(LostByGreenEdit(runwire.Broker, git.Adapter{}, k, c, root, "e2e/add_test.toy", strings.Replace(e2e, "= 5 ]", "= 5 ] # should be 5", 1)))
		},
		"against-last-green": func(t *testing.T, c runner.Config) {
			root := sinceRoot(t)
			after := judge.State{Result: lang.Green, RemovalTests: true, Units: map[lang.UnitID]bool{{".", "test_add"}: true, {".", "test_other"}: true}}
			judge.OfLost(LostSinceLastGreen(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc_test.toy", removed, after))
		},
		"changed-tests-since": func(t *testing.T, c runner.Config) {
			root := sinceRoot(t)
			fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), sinceStrengthened)
			judge.OfLost(LostBeforeMove(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc.toy", sinceCalc))
		},
	} {
		t.Run(route, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			c := headConfig()
			c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

			judged(t, c)

			b, err := os.ReadFile(c.Metrics)
			if err != nil {
				t.Fatal(err)
			}
			runs := 0
			for d := json.NewDecoder(bytes.NewReader(b)); d.More(); {
				var rec struct{ Msg, Route string }
				if err := d.Decode(&rec); err != nil {
					t.Fatal(err)
				}
				if rec.Msg != "pass 1 run" {
					continue
				}
				runs++
				if rec.Route != route {
					t.Errorf("a pass 1 run line has route %q, want %q", rec.Route, route)
				}
			}
			if runs == 0 {
				t.Errorf("no pass 1 run line in %s", b)
			}
		})
	}
}
