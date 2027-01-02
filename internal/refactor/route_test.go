package refactor

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// routesOf are the routes of the events of type E that heard has, each once
// in a row.
func routesOf[E domainevent.Event](heard *domaineventtest.Memory) []string {
	var routes []string
	for _, h := range heard.Heard() {
		if _, ok := h.Event.(E); ok {
			routes = append(routes, h.Of.Route)
		}
	}
	return slices.Compact(routes)
}

// The map of the last green that a judging refreshes first is part of its
// route: each tool run names it, and so does the judging's own event.
func TestChangedTestsSinceLogsItsRouteOnTheMapsRunsToo(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := behindRoot(t)
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), sinceStrengthened)
	c := headConfig()
	heard := hear(&c)

	ChangedTestsSince(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc.toy", sinceCalc)

	for _, h := range heard.Heard() {
		if h.Of.Route != "changed-tests-since" {
			t.Errorf("a %T has route %q, want changed-tests-since", h.Event, h.Of.Route)
		}
	}
	runs, judged := eventsOf[domainevent.ToolRan](heard), eventsOf[domainevent.ChangedTestsSinceJudged](heard)
	if len(runs) == 0 || len(judged) != 1 {
		t.Errorf("tool runs %v, judgings %v; want tool runs and one judging", runs, judged)
	}
}

// Each judging of changed tests by the mutants of every package they ran
// names itself in its runs of pass one (#1463).
func TestJudgingsOfChangedTestsLogTheirRoute(t *testing.T) {
	removed := strings.Replace(sinceTests, "test_sub", "test_other", 1)
	for route, judged := range map[string]func(t *testing.T, c runner.Config){
		"test-only": func(t *testing.T, c runner.Config) {
			e2e := ". ../calc.toy\ntest_e2e() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
			root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests, "e2e/add_test.toy": e2e})
			k := toyScripted{named: toyGreen, cov: toyCovE2E, after: toyReport("survived"), log: filepath.Join(t.TempDir(), "runs")}
			TestRefactorCheck(runwire.Broker, git.Adapter{}, k, c, root, "e2e/add_test.toy", strings.Replace(e2e, "= 5 ]", "= 5 ] # should be 5", 1))
		},
		"against-last-green": func(t *testing.T, c runner.Config) {
			root := sinceRoot(t)
			after := judge.State{Result: lang.Green, RemovalTests: true, Units: map[lang.UnitID]bool{{".", "test_add"}: true, {".", "test_other"}: true}}
			RemovalStep(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc_test.toy", removed, after)
		},
		"changed-tests-since": func(t *testing.T, c runner.Config) {
			root := sinceRoot(t)
			fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), sinceStrengthened)
			ChangedTestsSince(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc.toy", sinceCalc)
		},
	} {
		t.Run(route, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			c := headConfig()
			heard := hear(&c)

			judged(t, c)

			if got, want := routesOf[domainevent.PassOneRunPlanned](heard), []string{route}; !slices.Equal(got, want) {
				t.Errorf("the pass 1 runs have the routes %q, want %q", got, want)
			}
		})
	}
}
