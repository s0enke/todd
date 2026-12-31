package plain

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/runner"
)

// brokenBuild is toy whose coverage run does not build.
type brokenBuild struct{ toy.Toy }

func (brokenBuild) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"echo", "build-failed calc.toy"}}
}

// The plain run keeps nothing: asked twice, it runs twice, and its map holds
// the units it ran.
func TestPlainMapsRunsWhatItIsAsked(t *testing.T) {
	t.Parallel()
	p := Maps{L: toytest.PassesAsked{Log: filepath.Join(t.TempDir(), "log")}, C: runner.LoadConfig(), Dir: t.TempDir()}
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

	a := Maps{L: brokenBuild{}, C: runner.LoadConfig(), Dir: t.TempDir()}.Units("", nil, nil)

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

	a := Maps{L: toytest.EmptyOnTimeout{}, C: c, Dir: t.TempDir()}.Units("", nil, nil)

	if !a.TimedOut || a.Problem == "" {
		t.Errorf("got %+v, want a timeout and a problem", a)
	}
}
