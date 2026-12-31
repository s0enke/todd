package result

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
)

// asking is pinned that keeps the units of its plain runs, and whose
// PackagesOf fails with err if it is set.
type asking struct {
	pinned
	asked *[]lang.Unit
	err   error
}

func (k asking) UnitsCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	*k.asked = append(*k.asked, units...)
	return k.pinned.UnitsCommand(limit, units)
}

func (k asking) PackagesOf(stdout []byte, files []string) (map[string]string, error) {
	if k.err != nil {
		return nil, k.err
	}
	return k.pinned.PackagesOf(stdout, files)
}

// besideUnbuilt is toyProject with the last green's map green and the proven
// maps proven, and then a new package gen whose only file no build has.
func besideUnbuilt(t *testing.T, err error, green built, proven ...built) (root string, l asking) {
	t.Helper()
	t.Setenv("HOME", t.TempDir()) // the user cache's root on macOS
	root, log := toyProject(t)
	if err := runwire.Kept.SaveHead(root, green.in(t, root)); err != nil {
		t.Fatal(err)
	}
	for _, p := range proven {
		if err := runwire.Kept.SaveProven(root, p.in(t, root)); err != nil {
			t.Fatal(err)
		}
	}
	fixture.WriteFile(t, filepath.Join(root, "gen/gen.toy"), "#toy:build ignore\ngen() {\n\t:\n}\n")
	return root, asking{pinned: pinned{toolchain: "ours", log: log}, asked: &[]lang.Unit{}, err: err}
}

func ofGen(u lang.Unit) bool { return u.Package == "gen" }

// The check of a test edit does not run a new package that no file names
// (#2201): the package would read as code that does not build, and make the
// check amber.
func TestStateRunsNoUnnamedPackage(t *testing.T) {
	green := built{name: "test_add", calc: toyCalc, toolchain: "ours"}
	for _, c := range []struct {
		name, edit string
		want       lang.Result
	}{
		{"a weaker test", strings.Replace(toyTest, "= 5", "-ge 0", 1), lang.Green},
		{"a red test", strings.Replace(toyTest, "= 5", "= 6", 1), lang.Red},
	} {
		t.Run(c.name, func(t *testing.T) {
			root, l := besideUnbuilt(t, nil, green)

			s, problem := State(runwire.Kept, git.Adapter{}, l, config(), root, map[string]string{"calc_test.toy": c.edit}, false)

			if problem != "" || s.Result != c.want || slices.ContainsFunc(*l.asked, ofGen) {
				t.Errorf("got %v %q %q, ran %v; want %v and no run of gen", s.Result, s.Cause, problem, *l.asked, c.want)
			}
		})
		t.Run(c.name+", the listing fails", func(t *testing.T) {
			root, l := besideUnbuilt(t, errors.New("no JSON"), green)

			_, problem := State(runwire.Kept, git.Adapter{}, l, config(), root, map[string]string{"calc_test.toy": c.edit}, false)

			if !strings.Contains(problem, "no JSON") || len(*l.asked) != 0 {
				t.Errorf("problem %q, ran %v; want the message of the listing and no run", problem, *l.asked)
			}
		})
	}
}

// Nor does the choice of a production edit have such a package, against the
// last green's map or a proven one (#2201).
func TestChooseHasNoUnnamedPackage(t *testing.T) {
	wide := built{name: "green", calc: toyCalc, toolchain: "ours", ran: 50, idle: 49}
	for _, c := range []struct {
		name   string
		proven []built
		from   string
	}{
		{"the last green's map", nil, "green"},
		{"a proven map", []built{{name: "a", calc: toySwap, toolchain: "ours", ran: 1, idle: 98}}, "a"},
	} {
		t.Run(c.name, func(t *testing.T) {
			root, l := besideUnbuilt(t, nil, wide, c.proven...)

			ch, problem := choose(runwire.Kept, git.Adapter{}, l, config(), root, map[string]string{"calc.toy": toySwap})
			defer func() { _ = os.RemoveAll(ch.dir) }()

			if problem != "" || ch.units == nil || slices.ContainsFunc(ch.units, ofGen) {
				t.Errorf("units %v, problem %q; want some units and none of gen", ch.units, problem)
			}
			if got := ch.from.Map.Units[0].Test; got != c.from {
				t.Errorf("the map is %s, want %s", got, c.from)
			}
		})
	}
}

// A listing that fails ends the choice, and leaves no copy of the project:
// for the last green's map, and for a proven map if the last green has gen.
func TestChooseEndsIfTheListingFails(t *testing.T) {
	wide := built{name: "green", calc: toyCalc, toolchain: "ours", ran: 50, idle: 49}
	for _, c := range []struct {
		name   string
		proven []built // with one, the last green has gen
	}{
		{"the last green's map", nil},
		{"a proven map", []built{{name: "a", calc: toySwap, toolchain: "ours", ran: 1, idle: 98}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			root, l := besideUnbuilt(t, errors.New("no JSON"), wide, c.proven...)
			if c.proven != nil {
				if err := runwire.Kept.SaveHead(root, wide.in(t, root)); err != nil {
					t.Fatal(err)
				}
			}
			tmp := t.TempDir()
			t.Setenv("TMPDIR", tmp)

			ch, problem := choose(runwire.Kept, git.Adapter{}, l, config(), root, map[string]string{"calc.toy": toySwap})

			if !strings.Contains(problem, "no JSON") || ch.dir != "" {
				t.Errorf("dir %q, problem %q; want no dir and the message of the listing", ch.dir, problem)
			}
			if left, err := os.ReadDir(tmp); err != nil || len(left) != 0 {
				t.Errorf("left %v (%v), want nothing", left, err)
			}
		})
	}
}
