package runner

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/testrun"
)

// passesAsked is toy whose coverage run reports a pass of each unit it is
// asked for, test_all if asked for every unit, and notes in log the dir it
// ran in and what calc.toy holds there.
type passesAsked struct {
	toy.Toy
	log string
}

func (e passesAsked) Units(_ time.Duration, only []lang.Unit) *lang.Analysis {
	argv := []string{"sh", "-c", `{ pwd; cat calc.toy; } >> "$0"; for t; do echo "pass $t"; done`, e.log}
	if only == nil {
		return &lang.Analysis{Argv: append(argv, "test_all")}
	}
	for _, u := range only {
		argv = append(argv, u.Test)
	}
	return &lang.Analysis{Argv: argv}
}

func namesOf(units []lang.Unit) (names []string) {
	for _, u := range units {
		names = append(names, u.Test)
	}
	return names
}

// The plain run keeps nothing: asked twice, it runs twice, and its map holds
// the units it ran.
func TestPlainMapsRunsWhatItIsAsked(t *testing.T) {
	t.Parallel()
	p := PlainMaps{L: passesAsked{log: filepath.Join(t.TempDir(), "log")}, C: LoadConfig(), Dir: t.TempDir()}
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

		if a.Problem != "" || a.TimedOut || !slices.Equal(namesOf(a.Ran), tc.want) || !slices.Equal(namesOf(a.Map.Units), tc.want) {
			t.Errorf("%s: got %+v, want %v run and in the map", tc.name, a, tc.want)
		}
	}
}

// brokenBuild is toy whose coverage run does not build.
type brokenBuild struct{ toy.Toy }

func (brokenBuild) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"echo", "build-failed calc.toy"}}
}

// A plain run that builds no map is a problem that says why, with no unit.
func TestPlainMapsOfABrokenBuildIsAProblem(t *testing.T) {
	t.Parallel()

	a := PlainMaps{L: brokenBuild{}, C: LoadConfig(), Dir: t.TempDir()}.Units("", nil, nil)

	if !strings.Contains(a.Problem, "calc.toy") || a.TimedOut || a.Ran != nil || a.Map.Units != nil {
		t.Errorf("got %+v, want only a problem that names calc.toy", a)
	}
}

// A plain run killed at the test timeout is a timeout with a problem, even
// if what it printed parses.
func TestPlainMapsKilledAtTimeoutIsAProblem(t *testing.T) {
	t.Parallel()
	c := LoadConfig()
	c.TestTimeout = time.Second
	c.After = fireNow // the limit fires at once (#1081)

	a := PlainMaps{L: emptyOnTimeout{}, C: c, Dir: t.TempDir()}.Units("", nil, nil)

	if !a.TimedOut || a.Problem == "" {
		t.Errorf("got %+v, want a timeout and a problem", a)
	}
}

// The port as todd wires it runs in a copy of the tree asked for, which it
// removes, and keeps the map: asked again, it runs nothing.
func TestMapsRunsInItsOwnCopy(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo 1\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_all() {\n\t:\n}\n",
	})
	log := filepath.Join(t.TempDir(), "log")
	m := Maps(Kept, git.Adapter{}, passesAsked{log: log}, LoadConfig())
	q := testrun.MapQ{Root: root, Files: map[string]string{"calc.toy": "edited\n"}}

	first, again := m.Map(q), m.Map(q)

	if first.Problem != "" || !slices.Equal(namesOf(first.Ran), []string{"test_all"}) || again.Problem != "" || again.Ran != nil || !slices.Equal(namesOf(again.Map.Units), []string{"test_all"}) {
		t.Errorf("got %+v, then %+v; want test_all run once and in both maps", first, again)
	}
	b, _ := os.ReadFile(log)
	dir, content, _ := strings.Cut(string(b), "\n")
	if content != "edited\n" {
		t.Errorf("the run saw calc.toy %q, want the edited one, once", content)
	}
	if _, err := os.Stat(dir); dir == root || !os.IsNotExist(err) {
		t.Errorf("ran in %q (stat: %v), want a copy that is gone", dir, err)
	}
}

// A tree that cannot be copied, or a copy that cannot be read, is a problem.
func TestMapsOfNoTreeIsAProblem(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	none := filepath.Join(t.TempDir(), "none")
	l, c := passesAsked{log: filepath.Join(t.TempDir(), "log")}, LoadConfig()

	if a := Maps(Kept, git.Adapter{}, l, c).Map(testrun.MapQ{Root: none}); !strings.Contains(a.Problem, "could not copy the project") {
		t.Errorf("no tree: got %+v, want the copy's problem", a)
	}
	if a, _ := mapIn(Kept, git.Adapter{}, l, c, none, testrun.MapQ{Root: t.TempDir()}); !strings.Contains(a.Problem, "could not read the shadow copy") {
		t.Errorf("no copy: got %+v, want the scan's problem", a)
	}
}

// The tree that mapIn gives is the scanned copy's, in the environment of
// the project's runs: another environment's map is stale (#967, #1786).
func TestMapInGivesTheScannedTree(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo 1\n}\n"})
	l, c := passesAsked{log: filepath.Join(t.TempDir(), "log")}, LoadConfig()
	c.Env, c.ExecPrefix = []string{"A=1"}, "env B=1" // so that the environment is not empty

	_, now := mapIn(Kept, git.Adapter{}, l, c, root, testrun.MapQ{Root: root})

	if now.Files["calc.toy"] == "" || now.Environment != MapEnvironment(l, c, root) {
		t.Errorf("got files %v, environment %q; want calc.toy in the project's", now.Files, now.Environment)
	}
}

// ranBoth is an inner run in which test_add passed and test_sub failed.
type ranBoth struct{}

func (ranBoth) Units(string, map[string]string, []lang.Unit) testrun.MapA {
	return testrun.MapA{Ran: []lang.Unit{{Package: ".", Test: "test_add"}, {Package: ".", Test: "test_sub", Failed: true}}}
}

// A coverage run's pass is stored for its tree; a failure is not, as it may
// be a panic, which a units run tells (Q98).
func TestPassesStoredKeepsOnlyPasses(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo 1\n}\n"})
	c := LoadConfig()
	c.Cache = t.TempDir()
	c.Outcomes = &OutcomeCache{Lang: askedUnits{}, Root: root}

	files := map[string]string{"calc.toy": "edited\n"}

	a := PassesStored{ranBoth{}, git.Adapter{}, c}.Units(root, files, nil)

	c.Outcomes = &OutcomeCache{Lang: askedUnits{}, Root: root} // the next check
	stored := CacheOf(git.Adapter{}, c)
	known, rest := stored.Take(testrun.UnitsQ{Root: root, Files: files, Units: a.Ran})
	if !known[lang.UnitID{".", "test_add"}] || !slices.Equal(namesOf(rest), []string{"test_sub"}) {
		t.Errorf("stored %v, not stored %v; want the pass stored and test_sub not", known, namesOf(rest))
	}
	if known, _ := stored.Take(testrun.UnitsQ{Root: root, Units: a.Ran}); len(known) != 0 {
		t.Errorf("stored %v for the tree without the files set, want nothing", known)
	}
}
