package result

import (
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// namer is toy whose listing is the shell script list, and whose PackagesOf
// names the files of names, or fails with err.
type namer struct {
	toy.Toy
	list  string
	names map[string]string
	err   error
}

func (n namer) DepsCommand() []string { return []string{"sh", "-c", n.list} }
func (n namer) PackagesOf(_ []byte, files []string) (map[string]string, error) {
	of := map[string]string{}
	for _, f := range files {
		if name, ok := n.names[f]; ok {
			of[f] = name
		}
	}
	return of, n.err
}

// todd runs no package that no file of the tree names (#2201, Q158), and
// lists the tree only for a package run whole.
func TestRunnableUnits(t *testing.T) {
	app, gen := lang.Unit{Package: "app"}, lang.Unit{Package: "gen"}
	appTest, genTest := lang.Unit{Package: "app", Test: "TestApp"}, lang.Unit{Package: "gen", Test: "TestGen"}
	names := map[string]string{"app/a.x": "app"}
	for _, c := range []struct {
		name        string
		l           namer
		units, want []lang.Unit
	}{
		{"a package that no file names", namer{list: "true", names: names}, []lang.Unit{gen, app}, []lang.Unit{app}},
		{"its named tests too", namer{list: "true", names: names}, []lang.Unit{app, genTest}, []lang.Unit{app}},
		{"no unit left is not all", namer{list: "true", names: names}, []lang.Unit{gen}, []lang.Unit{}},
		{"a name of a file the tree does not have", namer{list: "true", names: map[string]string{"app/a.x": "app", "gen/gone.x": "gen"}}, []lang.Unit{gen, app}, []lang.Unit{app}},
		{"a name of a directory", namer{list: "true", names: map[string]string{"app/a.x": "app", "gen": "gen"}}, []lang.Unit{gen, app}, []lang.Unit{app}},
		{"a name is not known", namer{list: "true", names: map[string]string{"app/a.x": "app", "gen/g.x": ""}}, []lang.Unit{gen, app}, []lang.Unit{gen, app}},
		{"only named tests: no listing", namer{list: "exit 1", names: names}, []lang.Unit{appTest, genTest}, []lang.Unit{appTest, genTest}},
		{"all: no listing", namer{list: "exit 1"}, nil, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			fixture.WriteFile(t, filepath.Join(dir, "app/a.x"), "a\n")
			fixture.WriteFile(t, filepath.Join(dir, "gen/g.x"), "g\n")

			got, problem := runnableUnits(c.l, config(), dir, nil, c.units)

			if problem != "" || !reflect.DeepEqual(got, c.want) {
				t.Errorf("got %#v, problem %q; want %#v", got, problem, c.want)
			}
		})
	}
}

// A listing that todd stops at the time limit is a problem too.
func TestRunnableUnitsListingTimesOut(t *testing.T) {
	conf := config()
	conf.After = func(time.Duration) <-chan time.Time { // the limit fires at once
		up := make(chan time.Time, 1)
		up <- time.Now()
		return up
	}

	got, problem := runnableUnits(namer{list: "exec sleep 30"}, conf, t.TempDir(), nil, []lang.Unit{{Package: "app"}})

	if !strings.Contains(problem, "timed out true") || got != nil {
		t.Errorf("units %v, problem %q; want no units and the timeout", got, problem)
	}
}

// So is a tree that todd cannot read, before any listing.
func TestRunnableUnitsUnreadableTree(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "gone")

	got, problem := runnableUnits(namer{list: "true"}, config(), dir, nil, []lang.Unit{{Package: "app"}})

	if !strings.Contains(problem, "no such file or directory") || strings.Contains(problem, "listing") || got != nil {
		t.Errorf("units %v, problem %q; want no units and the error of the tree", got, problem)
	}
}

// A listing that fails is a problem with the command and the message of the
// tool (Q104).
func TestRunnableUnitsListingFails(t *testing.T) {
	for _, c := range []struct {
		name string
		l    namer
		want []string
	}{
		{"nothing printed", namer{list: "echo broken go.mod >&2; exit 3"}, []string{"exit 3", "broken go.mod"}},
		{"something printed", namer{list: "echo app; exit 3"}, []string{"exit 3"}},
		{"not readable", namer{list: "echo app", err: errors.New("no JSON")}, []string{"no JSON"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, problem := runnableUnits(c.l, config(), t.TempDir(), nil, []lang.Unit{{Package: "app"}})

			for _, want := range append(c.want, c.l.list) {
				if !strings.Contains(problem, want) {
					t.Errorf("problem %q, want it to have %q", problem, want)
				}
			}
			if got != nil {
				t.Errorf("units %v beside a problem", got)
			}
		})
	}
}
