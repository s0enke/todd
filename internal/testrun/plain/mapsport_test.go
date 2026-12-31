package plain

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
)

// brokenBuild is toy whose coverage run does not build.
type brokenBuild struct{ toy.Toy }

func (brokenBuild) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"echo", "build-failed calc.toy"}}
}

// ranBoth is an inner run in which test_add passed and test_sub failed.
type ranBoth struct{}

func (ranBoth) Units(string, map[string]string, []lang.Unit) testrun.MapA {
	return testrun.MapA{Ran: []lang.Unit{{Package: ".", Test: "test_add"}, {Package: ".", Test: "test_sub", Failed: true}}}
}

// The plain run keeps nothing: asked twice, it runs twice, and its map holds
// the units it ran.
func TestPlainMapsRunsWhatItIsAsked(t *testing.T) {
	t.Parallel()
	p := runner.PlainMaps{L: toytest.PassesAsked{Log: filepath.Join(t.TempDir(), "log")}, C: runner.LoadConfig(), Dir: t.TempDir()}
	for _, tc := range []struct {
		name string
		only []lang.Unit
		want []string
	}{
		{"every unit", nil, []string{"test_all"}},
		{"every unit again", nil, []string{"test_all"}},
		{"one unit", []lang.Unit{{Package: ".", Test: "test_add"}}, []string{"test_add"}},
	} {
		a := p.Units("", nil, tc.only)

		if a.Problem != "" || a.TimedOut || !slices.Equal(toytest.NamesOf(a.Ran), tc.want) || !slices.Equal(toytest.NamesOf(a.Map.Units), tc.want) {
			t.Errorf("%s: got %+v, want %v run and in the map", tc.name, a, tc.want)
		}
	}
}

// A plain run that builds no map is a problem that says why, with no unit.
func TestPlainMapsOfABrokenBuildIsAProblem(t *testing.T) {
	t.Parallel()

	a := runner.PlainMaps{L: brokenBuild{}, C: runner.LoadConfig(), Dir: t.TempDir()}.Units("", nil, nil)

	if !strings.Contains(a.Problem, "calc.toy") || a.TimedOut || a.Ran != nil || a.Map.Units != nil {
		t.Errorf("got %+v, want only a problem that names calc.toy", a)
	}
}

// A plain run killed at the test timeout is a timeout with a problem, even
// if what it printed parses.
func TestPlainMapsKilledAtTimeoutIsAProblem(t *testing.T) {
	t.Parallel()
	c := runner.LoadConfig()
	c.TestTimeout = time.Second
	c.After = toytest.FireNow // the limit fires at once (#1081)

	a := runner.PlainMaps{L: toytest.EmptyOnTimeout{}, C: c, Dir: t.TempDir()}.Units("", nil, nil)

	if !a.TimedOut || a.Problem == "" {
		t.Errorf("got %+v, want a timeout and a problem", a)
	}
}

// A coverage run's pass is stored for its tree; a failure is not, as it may
// be a panic, which a units run tells (Q98).
func TestPassesStoredKeepsOnlyPasses(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo 1\n}\n"})
	c := runner.LoadConfig()
	c.Cache = t.TempDir()
	c.Outcomes = &runner.OutcomeCache{Lang: toytest.AskedUnits{}, Root: root}

	files := map[string]string{"calc.toy": "edited\n"}

	a := runner.PassesStored{ranBoth{}, git.Adapter{}, c}.Units(root, files, nil)

	c.Outcomes = &runner.OutcomeCache{Lang: toytest.AskedUnits{}, Root: root} // the next check
	stored := runner.CacheOf(git.Adapter{}, c)
	known, rest := stored.Take(testrun.UnitsQ{Root: root, Files: files, Units: a.Ran})
	if !known[lang.UnitID{".", "test_add"}] || !slices.Equal(toytest.NamesOf(rest), []string{"test_sub"}) {
		t.Errorf("stored %v, not stored %v; want the pass stored and test_sub not", known, toytest.NamesOf(rest))
	}
	if known, _ := stored.Take(testrun.UnitsQ{Root: root, Units: a.Ran}); len(known) != 0 {
		t.Errorf("stored %v for the tree without the files set, want nothing", known)
	}
}
