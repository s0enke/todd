package result

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
)

// moved is pinned whose module has another name than in every map: each
// package is now below "new". Its plain run of every test writes the file all.
type moved struct {
	pinned
	all string
}

func (k moved) PackagesOf(stdout []byte, files []string) (map[string]string, error) {
	of, err := k.pinned.PackagesOf(stdout, files)
	for f, name := range of {
		of[f] = "new/" + name
	}
	return of, err
}

func (k moved) TestCommand(limit time.Duration) []string {
	return append([]string{"sh", "-c", `echo all >> "$1"; shift; exec "$@"`, "sh", k.all}, k.pinned.TestCommand(limit)...)
}

// movedProject is toyProject with the last green's map green, and then a new
// package gen, which the map gives its old name.
func movedProject(t *testing.T, green built) (root string, l moved) {
	t.Helper()
	t.Setenv("HOME", t.TempDir()) // the user cache's root on macOS
	root, log := toyProject(t)
	if err := runwire.Kept.SaveHead(root, green.in(t, root)); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "gen/gen.toy"), "gen() {\n\t:\n}\n")
	return root, moved{pinned: pinned{toolchain: "ours", log: log}, all: filepath.Join(t.TempDir(), "all")}
}

// The module has another name since the last green (#2201): the check runs
// every test, as the map's names say nothing about the packages of now.
func TestStateOfARenamedModuleRunsAllTests(t *testing.T) {
	for _, c := range []struct{ name, file, content string }{
		{"a production edit that breaks a test", "calc.toy", toySub},
		{"a red test edit", "calc_test.toy", strings.Replace(toyTest, "= 5", "= 6", 1)},
	} {
		t.Run(c.name, func(t *testing.T) {
			root, l := movedProject(t, built{name: "test_add", calc: toyCalc, toolchain: "ours"})

			s, problem := State(runwire.Kept, git.Adapter{}, l, config(), root, map[string]string{c.file: c.content}, false)

			if _, err := os.Stat(l.all); problem != "" || s.Result != lang.Red || err != nil {
				t.Errorf("got %v %q, problem %q, the log of all tests: %v; want red and a run of all tests", s.Result, s.Cause, problem, err)
			}
		})
	}
}

// So does the choice of a production edit, and a proven map with the old
// names cannot answer.
func TestChooseOfARenamedModule(t *testing.T) {
	wide := built{name: "green", calc: toyCalc, toolchain: "ours", ran: 50, idle: 49}
	t.Run("the last green's map", func(t *testing.T) {
		root, l := movedProject(t, wide)

		ch, problem := choose(runwire.Kept, git.Adapter{}, l, config(), root, map[string]string{"calc.toy": toySwap})
		defer func() { _ = os.RemoveAll(ch.dir) }()

		if problem != "" || ch.units != nil {
			t.Errorf("units %v, problem %q; want every test", ch.units, problem)
		}
	})
	t.Run("a proven map", func(t *testing.T) {
		root, l := movedProject(t, wide)
		if err := runwire.Kept.SaveProven(root, built{name: "a", calc: toySwap, toolchain: "ours", ran: 1, idle: 98}.in(t, root)); err != nil {
			t.Fatal(err)
		}
		fixture.WriteFile(t, filepath.Join(root, "late/late.toy"), "late() {\n\t:\n}\n") // new to the proven map
		if err := runwire.Kept.SaveHead(root, wide.in(t, root)); err != nil {            // the last green has it
			t.Fatal(err)
		}

		ch, problem := choose(runwire.Kept, git.Adapter{}, l, config(), root, map[string]string{"calc.toy": toySwap})
		defer func() { _ = os.RemoveAll(ch.dir) }()

		if problem != "" || len(ch.units) == 0 || ch.from.Map.Units[0].Test != "green" {
			t.Errorf("units %v, problem %q, the map is %s; want units of the last green's map", ch.units, problem, ch.from.Map.Units[0].Test)
		}
	})
}
