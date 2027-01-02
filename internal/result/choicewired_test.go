package result

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// oursCanned is toyCanned with the toolchain of the maps the tests build.
type oursCanned struct{ toyCanned }

func (oursCanned) Fingerprint() []string { return []string{"echo", "ours"} }

// check is a way to check an edit.
type check func(lang.Language, runner.Config, string, map[string]string) (judge.State, string)

// onGreen, onRed and before are the checks of a production edit on a green
// tree and on a red one, and the run for the state before an edit.
func onGreen(l lang.Language, c runner.Config, root string, files map[string]string) (judge.State, string) {
	return AfterGreen(runwire.Kept, git.Adapter{}, l, c, root, files)
}

func onRed(l lang.Language, c runner.Config, root string, files map[string]string) (judge.State, string) {
	return State(runwire.Kept, git.Adapter{}, l, c, root, files, true)
}

func before(l lang.Language, c runner.Config, root string, files map[string]string) (judge.State, string) {
	return State(runwire.Kept, git.Adapter{}, l, c, root, files, false)
}

// A production edit's coverage run asks for the units the choice names, on
// green and on red (#1768): against the proven map of the same edit only
// the failed ones, and on red nothing runs if none failed. The run for the
// state before an edit stays on the last green. No copy is left behind.
func TestProductionEditRunsTheChoice(t *testing.T) {
	proven := func(size int) []domainevent.AffectedUnitsChosen {
		return []domainevent.AffectedUnitsChosen{{Gate: "open", Picked: "proven", LastGreen: 5, Proven: []int{size}}}
	}
	for _, c := range []struct {
		name   string
		check  check
		failed int
		choice []domainevent.AffectedUnitsChosen
		runs   []string
	}{
		{"on green", onGreen, 1, proven(1), []string{"dirty", "map"}},
		{"on red", onRed, 1, proven(1), []string{"dirty", "map"}},
		{"on red, none failed", onRed, 0, proven(0), []string{"dirty"}},
		{"the state before an edit", before, 1, nil, []string{"dirty", "units"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			root, log := toyProject(t)
			if err := runwire.Kept.SaveHead(root, built{name: "green", calc: toyCalc, toolchain: "ours", ran: 5}.in(t, root)); err != nil {
				t.Fatal(err)
			}
			if err := runwire.Kept.SaveProven(root, built{name: "a", calc: toySwap, toolchain: "ours", ran: 5, failed: c.failed}.in(t, root)); err != nil {
				t.Fatal(err)
			}
			conf := config()
			heard := hear(&conf)
			tmp := t.TempDir()
			t.Setenv("TMPDIR", tmp)
			l := oursCanned{toyCanned{dirty: toyNone, all: toyGreen, units: toyGreen, cov: "pass failed_0\n", log: log}}

			s, problem := c.check(l, conf, root, map[string]string{"calc.toy": toySwap})

			if problem != "" || s.Result != lang.Green {
				t.Errorf("got %v %q, want green", s.Result, problem)
			}
			if got := choicesOf(heard); !reflect.DeepEqual(got, c.choice) {
				t.Errorf("choice %+v, want %+v", got, c.choice)
			}
			if got := testRuns(t, log); !slices.Equal(got, c.runs) {
				t.Errorf("runs %v, want %v", got, c.runs)
			}
			if left, _ := os.ReadDir(tmp); len(left) != 0 {
				t.Errorf("%v left behind, want no copy", left)
			}
		})
	}
}

// noRoom is toyCanned whose dirty run leaves no place for a further copy.
type noRoom struct {
	toyCanned
	fill func()
}

func (k noRoom) NamedTestsCommand(d time.Duration, names []string) []string {
	k.fill()
	return k.toyCanned.NamedTestsCommand(d, names)
}

// A project that cannot be copied for the choice is the check's problem, on
// green and on red.
func TestProductionEditCannotCopyForTheChoice(t *testing.T) {
	for _, c := range []struct {
		name  string
		check check
	}{{"on green", onGreen}, {"on red", onRed}} {
		t.Run(c.name, func(t *testing.T) {
			root, log := toyProject(t)
			gone := filepath.Join(t.TempDir(), "gone")
			t.Setenv("TMPDIR", os.TempDir()) // set back after the test
			var want string
			l := noRoom{toyCanned{dirty: toyNone, all: toyGreen, units: toyGreen, cov: "pass test_add\n", log: log}, func() {
				if err := os.Setenv("TMPDIR", gone); err != nil {
					t.Error(err)
				}
				_, want = runner.ShadowWith(git.Adapter{}, root, nil)
			}}

			_, problem := c.check(l, config(), root, map[string]string{"calc.toy": toySwap})

			if want == "" || problem != want {
				t.Errorf("problem %q, want %q", problem, want)
			}
		})
	}
}
