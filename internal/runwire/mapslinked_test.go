package runwire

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
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
)

// linking is toy whose package links what links says, listed by the command
// list. Its coverage run notes the tests asked for in log, "every" for all,
// "whole" for the package.
type linking struct {
	toy.Toy
	log   string
	list  []string
	links []string
	err   error
}

func (l linking) DepsCommand() []string { return l.list }

func (l linking) ParseDeps([]byte) (map[string][]string, error) {
	if l.err != nil {
		return nil, l.err
	}
	return map[string][]string{".": l.links}, nil
}

func (l linking) Units(_ time.Duration, only []lang.Unit) *lang.Analysis {
	asked := "every"
	if only != nil {
		asked = "whole"
	}
	for _, u := range only {
		asked += u.Test
	}
	return &lang.Analysis{Argv: []string{"sh", "-c", `echo "$1" >> "$0"; echo "pass test_all"`, l.log, asked}}
}

// The map refresh as todd wires it lists what the tree links, and runs the
// package whole if that is not what the kept map knows (Q66, #2229). A
// language without a package graph runs nothing for it, and a list that
// fails runs every unit.
func TestMapsListsWhatTheTreeLinks(t *testing.T) {
	works := []string{"true"}
	for _, tc := range []struct {
		name  string
		list  []string
		links []string
		err   error
		want  []string // the runs: of the first map, then of the second
	}{
		{"the same links", works, []string{"."}, nil, []string{"every"}},
		{"other links", works, []string{".", "side"}, nil, []string{"every", "whole"}},
		{"no package graph", works, nil, lang.ErrNoPackageGraph, []string{"every"}},
		{"a list that does not parse", works, nil, errors.New("no list"), []string{"every", "every"}},
		{"a list that prints and exits 1", []string{"sh", "-c", "echo x; exit 1"}, []string{"."}, nil, []string{"every", "every"}},
		{"a list that cannot start", []string{"/no/such/command"}, []string{"."}, nil, []string{"every", "every"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{
				"calc.toy":      "add() {\n\techo 1\n}\n",
				"calc_test.toy": ". ./calc.toy\ntest_all() {\n\t:\n}\n",
			})
			log := filepath.Join(t.TempDir(), "log")
			q := testrun.MapQ{Root: root}
			first := linking{log: log, list: works, links: []string{"."}}
			second := linking{log: log, list: tc.list, links: tc.links, err: tc.err}

			a, b := runner.Maps(runner.Kept, git.Adapter{}, first, runner.LoadConfig()).Map(q), runner.Maps(runner.Kept, git.Adapter{}, second, runner.LoadConfig()).Map(q)

			if a.Problem != "" || b.Problem != "" {
				t.Fatalf("problems %q and %q, want none", a.Problem, b.Problem)
			}
			ran, _ := os.ReadFile(log)
			if got := strings.Fields(string(ran)); !slices.Equal(got, tc.want) {
				t.Errorf("ran %v, want %v", got, tc.want)
			}
		})
	}
}

// A list that is killed at the test timeout is one that failed.
func TestLinkedOfAListKilledAtTheTimeout(t *testing.T) {
	t.Parallel()
	c := runner.LoadConfig()
	c.TestTimeout = time.Second
	c.After = toytest.FireNow // the limit fires at once (#1081)

	if links, ok := runner.Linked(linking{list: []string{"sleep", "60"}, links: []string{"."}}, c, t.TempDir()); links != nil || ok {
		t.Errorf("got %v, %v; want no links of a list that failed", links, ok)
	}
}
