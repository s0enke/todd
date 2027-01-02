package start

import (
	"maps"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// The function of more.toy, which no test uses.
const (
	unused       = "more() {\n\techo 1\n}\n"
	repaired     = "more() {\n\techo 2\n}\n"
	doesNotBuild = "more() {\n\tBROKEN\n}\n"
	doesNotParse = "more() {\n\tBROKEN\n"
)

// building is toy whose coverage run reads the tree: more.toy does not build
// if it says BROKEN, else test_add runs, if it is asked for, and passes if
// calc.toy adds. It notes in asked what each run was asked for, and lists no
// packages.
type building struct {
	toy.Toy
	asked *[]string
}

func (b building) Units(_ time.Duration, only []lang.Unit) *lang.Analysis {
	asked := "every unit"
	if only != nil {
		asked = "none"
		for i, u := range only {
			if i == 0 {
				asked = u.Test
			} else {
				asked += " " + u.Test
			}
		}
	}
	*b.asked = append(*b.asked, asked)
	return &lang.Analysis{Argv: []string{"sh", "-c", `if grep -q BROKEN more.toy; then
	echo build-failed more.toy
elif [ "$1" != none ]; then
	echo ran calc.toy 2
	if grep -q + calc.toy; then echo pass test_add; else echo fail test_add; fi
fi`, "sh", asked}}
}

func (building) DepsCommand() []string { return []string{"true"} }

// with is the calc project with calc.toy as prod and more.toy as more.
func with(prod, more string) files {
	fs := calc(prod)
	fs["more.toy"] = more
	return fs
}

// Each start of a row of changes gives the true result of its tree, also
// where only code that no test uses is broken. A tree that does not build
// leaves the older kept map, so the next start runs no more than it leaves
// stale. No tree gets a second start (#2065).
func TestBeforeOfChangesInARow(t *testing.T) {
	test := lang.UnitID{".", "test_add"}
	green := judge.State{Result: lang.Green, Units: map[lang.UnitID]bool{test: true}}
	red := judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{test: false}}
	amber := judge.State{Result: lang.Amber, Cause: "compile-error", Units: map[lang.UnitID]bool{}}
	type step struct {
		disk  files
		asked string
		want  judge.State
	}
	row := func(broken string) []step {
		return []step{
			{with(add, unused), "every unit", green},
			{with(add, broken), "none", amber},
			{with(add, repaired), "none", green},
			{with(sub, repaired), "test_add", red},
			{with(add, repaired), "none", green},
		}
	}
	for _, tc := range []struct {
		name  string
		steps []step
	}{
		{"it does not build", row(doesNotBuild)},
		{"todd cannot read it", row(doesNotParse)},
		{"first it does not build", []step{{with(add, doesNotBuild), "every unit", amber}, {with(add, repaired), "every unit", green}}},
		{"first todd cannot read it", []step{{with(add, doesNotParse), "none", amber}, {with(add, repaired), "every unit", green}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := ownCache(t)
			root, repo := vcstest.Committed(t, tc.steps[0].disk)
			var asked, want []string
			l := building{asked: &asked}
			for i, s := range tc.steps {
				fixture.WriteFiles(t, root, s.disk)

				got, started, problem := Before(runwire.Broker, runwire.Kept, repo, l, c, root)

				if !started || problem != "" || !reflect.DeepEqual(got, s.want) {
					t.Errorf("step %d: got %+v, started %v, problem %q; want a start: %+v", i, got, started, problem, s.want)
				}
				k, built := keptOf(root), s.want.Result != lang.Amber
				if !maps.Equal(k.record.Files, s.disk.hashes()) || !maps.Equal(k.seen, s.disk.code().hashes()) {
					t.Errorf("step %d: record %v, seen tree %v; want both of the disk", i, k.record, k.seen)
				}
				if k.mapped != built || built && !maps.Equal(k.cov.Tree.Files, s.disk.hashes()) {
					t.Errorf("step %d: map %+v (%v), want one of the disk: %v", i, k.cov, k.mapped, built)
				}
				if _, again, problem := Before(runwire.Broker, runwire.Kept, repo, l, c, root); again || problem != "" {
					t.Errorf("step %d: started again %v, problem %q; want no second start", i, again, problem)
				}
				if want = append(want, s.asked); !reflect.DeepEqual(asked, want) {
					t.Fatalf("step %d: asked for %q, want %q", i, asked, want)
				}
			}
		})
	}
}

// A run that did not take place tells nothing about the tree, also if no
// unit is stale or todd cannot read the tree: no start, and nothing is
// written (#2065). The exec prefix is the same script in both starts, as
// another prefix would leave every unit stale.
func TestBeforeOfNoRunOfABrokenTree(t *testing.T) {
	for name, stop := range map[string]func(t *testing.T, c *runner.Config, prefix string){
		"out of time": func(_ *testing.T, c *runner.Config, _ string) {
			c.Until = time.Now().Add(-time.Second)
			c.After = func(time.Duration) <-chan time.Time {
				at := make(chan time.Time, 1)
				at <- time.Now()
				return at
			}
		},
		"cancelled": func(_ *testing.T, c *runner.Config, _ string) {
			gone := make(chan struct{})
			close(gone)
			c.Done = gone
		},
		"the exec prefix fails": func(t *testing.T, _ *runner.Config, prefix string) {
			fixture.WriteFile(t, prefix, "exit 1\n")
		},
		"the exec prefix prints its error": func(t *testing.T, _ *runner.Config, prefix string) {
			fixture.WriteFile(t, prefix, "echo no container\nexit 1\n")
		},
	} {
		for kind, broken := range map[string]string{"it does not build": doesNotBuild, "todd cannot read it": doesNotParse} {
			t.Run(name+", "+kind, func(t *testing.T) {
				c := ownCache(t)
				prefix := filepath.Join(t.TempDir(), "prefix.sh")
				fixture.WriteFile(t, prefix, "\"$@\"\n")
				c.ExecPrefix = "sh " + prefix
				root, repo := vcstest.Committed(t, with(add, unused))
				l := building{asked: new([]string)}
				Before(runwire.Broker, runwire.Kept, repo, l, c, root)
				before, lines := keptOf(root), startLines(t, c)
				older, _ := runwire.Kept.Latest(root)
				fixture.WriteFile(t, filepath.Join(root, "more.toy"), broken)
				stop(t, &c, prefix)

				got, started, problem := Before(runwire.Broker, runwire.Kept, repo, l, c, root)

				if started || problem == "" || !reflect.DeepEqual(got, judge.State{}) {
					t.Errorf("got %+v, started %v, problem %q; want only a problem", got, started, problem)
				}
				want := []string{"every unit", "none"}
				if broken == doesNotBuild { // todd reads this tree, but the stopped listing leaves every unit stale (#2229)
					want[1] = "every unit"
				}
				if !reflect.DeepEqual(*l.asked, want) {
					t.Errorf("asked for %q, want %q", *l.asked, want)
				}
				if after := keptOf(root); !reflect.DeepEqual(after, before) || !reflect.DeepEqual(startLines(t, c), lines) {
					t.Errorf("kept %+v, lines %v; want all as before: %+v, %v", after, startLines(t, c), before, lines)
				}
				if newest, _ := runwire.Kept.Latest(root); !reflect.DeepEqual(newest, older) {
					t.Errorf("newest kept map %+v, want it as before: %+v", newest, older)
				}
			})
		}
	}
}

// With toy itself: a file that no test uses does not parse, and the start is
// amber compile-error (#2065).
func TestBeforeOnToyOfAFileThatDoesNotParse(t *testing.T) {
	c := ownCache(t)
	root, repo := vcstest.Committed(t, with(add, unused))
	if got, started, problem := Before(runwire.Broker, runwire.Kept, repo, toy.Toy{}, c, root); !started || problem != "" || got.Result != lang.Green {
		t.Fatalf("got %+v, started %v, problem %q; want a start, green", got, started, problem)
	}
	fixture.WriteFile(t, filepath.Join(root, "more.toy"), doesNotParse)

	got, started, problem := Before(runwire.Broker, runwire.Kept, repo, toy.Toy{}, c, root)

	if !started || problem != "" || got.Result != lang.Amber || got.Cause != "compile-error" {
		t.Errorf("got %+v, started %v, problem %q; want a start, amber compile-error", got, started, problem)
	}
}
