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
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// unmapped is toy whose coverage run is cov and whose plain run is plain. It
// notes each of the two in runs when todd asks for its command, before it
// runs. With untold its plain run has a result for no unit. It lists no
// packages.
type unmapped struct {
	toy.Toy
	cov, plain []string
	untold     bool
	runs       *[]string
}

func (u unmapped) Units(time.Duration, []lang.Unit) *lang.Analysis {
	*u.runs = append(*u.runs, "coverage")
	return &lang.Analysis{Argv: u.cov}
}

func (u unmapped) TestCommand(time.Duration) []string {
	*u.runs = append(*u.runs, "plain")
	return u.plain
}

func (u unmapped) UnitResults(stdout []byte) map[lang.UnitID]bool {
	if u.untold {
		return nil
	}
	return u.Toy.UnitResults(stdout)
}

func (unmapped) DepsCommand() []string { return []string{"true"} }

// last is the run that runs noted last, "" if none.
func last(runs []string) string {
	if len(runs) == 0 {
		return ""
	}
	return runs[len(runs)-1]
}

// firesIn is a clock whose limits fire at once in the run named, and never in
// another one.
func firesIn(run string, runs *[]string) func(time.Duration) <-chan time.Time {
	return func(time.Duration) <-chan time.Time {
		at := make(chan time.Time, 1)
		if last(*runs) == run {
			at <- time.Now()
		}
		return at
	}
}

// If todd can build no map and the adapter gives no reason, all tests run
// plainly. Their result is that of the start, with a record and without a map
// (#2097).
func TestBeforeOfNoMapTakesThePlainRun(t *testing.T) {
	test, other := lang.UnitID{".", "test_add"}, lang.UnitID{".", "test_sub"}
	for _, tc := range []struct {
		name, plain string
		want        judge.State
	}{
		{"green", "pass test_add\n", judge.State{Result: lang.Green, Units: map[lang.UnitID]bool{test: true}}},
		{"red", "pass test_add\nfail test_sub\n", judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{test: true, other: false}}},
		{"amber", "pass test_add\npanic test_sub\n", judge.State{Result: lang.Amber, Cause: "panic", Units: map[lang.UnitID]bool{test: true, other: false}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := ownCache(t)
			root, repo := vcstest.Committed(t, calc(add))
			was{calc(sub), calc(sub)}.save(t, root)
			l := unmapped{cov: []string{"false"}, plain: []string{"printf", "%s", tc.plain}, runs: new([]string)}

			got, started, problem := Before(runwire.Broker, runwire.Kept, repo, l, c, root)

			if !started || problem != "" || !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %+v, started %v, problem %q; want a start: %+v", got, started, problem, tc.want)
			}
			k := keptOf(root)
			if !maps.Equal(k.record.Files, calc(add).hashes()) || !maps.Equal(k.seen, calc(add).code().hashes()) || k.mapped {
				t.Errorf("record %v, seen tree %v, mapped %v; want both of the disk and no map", k.record, k.seen, k.mapped)
			}
			lines := startLines(t, c)
			if len(lines) != 1 || lines[0]["result"] != tc.want.Result.String() || lines[0]["units"] != float64(len(tc.want.Units)) {
				t.Errorf("start lines %v, want one: %v of %d units", lines, tc.want.Result, len(tc.want.Units))
			}
			if _, again, problem := Before(runwire.Broker, runwire.Kept, repo, l, c, root); again || problem != "" {
				t.Errorf("started again %v, problem %q; want no second start", again, problem)
			}
			if want := []string{"coverage", "plain"}; !reflect.DeepEqual(*l.runs, want) {
				t.Errorf("ran %q, want %q", *l.runs, want)
			}
		})
	}
}

// If the adapter says that the tree does not build, no plain run follows
// (#2097).
func TestBeforeOfNoBuildMakesNoPlainRun(t *testing.T) {
	c := ownCache(t)
	root, repo := vcstest.Committed(t, calc(add))
	l := unmapped{cov: []string{"printf", "%s", noBuild}, plain: []string{"echo", "pass test_add"}, runs: new([]string)}

	got, started, problem := Before(runwire.Broker, runwire.Kept, repo, l, c, root)

	if !started || problem != "" || got.Result != lang.Amber || got.Cause != "compile-error" {
		t.Errorf("got %+v, started %v, problem %q; want a start, amber compile-error", got, started, problem)
	}
	if want := []string{"coverage"}; !reflect.DeepEqual(*l.runs, want) {
		t.Errorf("ran %q, want %q", *l.runs, want)
	}
}

// A plain run that saw no test is no start: it was stopped, it found zero
// tests, or it has a result for no unit. A coverage run of no unit that was
// killed gets no plain run. Nothing is written, and the problem is that of
// the coverage run (#2097).
func TestBeforeOfAPlainRunThatSawNoTest(t *testing.T) {
	hangs, fails, passed := []string{"sleep", "60"}, []string{"false"}, []string{"echo", "pass test_add"}
	both := []string{"coverage", "plain"}
	for _, tc := range []struct {
		name       string
		more       string // more.toy
		cov, plain []string
		untold     bool
		fires      string // the run whose limit fires at once
		until      time.Duration
		runs       []string
	}{
		{name: "killed at its limit", more: unused, cov: fails, plain: hangs, fires: "plain", runs: both},
		{name: "out of time", more: unused, cov: fails, plain: hangs, fires: "plain", until: 30 * time.Second, runs: both},
		{name: "zero tests, though a unit has a result", more: unused, cov: fails, plain: []string{"echo", "no container"}, runs: both},
		{name: "another cause, and no unit has a result", more: unused, cov: fails, plain: []string{"echo", "build-failed calc.toy"}, untold: true, runs: both},
		{name: "a coverage run of no unit killed at its limit", more: doesNotParse, cov: hangs, plain: passed, fires: "coverage", runs: []string{"coverage"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := ownCache(t)
			root, repo := vcstest.Committed(t, with(add, tc.more))
			was{calc(sub), calc(sub)}.save(t, root)
			before := keptOf(root)
			l := unmapped{cov: tc.cov, plain: tc.plain, untold: tc.untold, runs: new([]string)}
			c.After = firesIn(tc.fires, l.runs)
			if tc.until != 0 {
				c.Until = time.Now().Add(tc.until)
			}

			got, started, problem := Before(runwire.Broker, runwire.Kept, repo, l, c, root)

			if started || problem == "" || !reflect.DeepEqual(got, judge.State{}) {
				t.Errorf("got %+v, started %v, problem %q; want only a problem", got, started, problem)
			}
			if after := keptOf(root); !reflect.DeepEqual(after, before) || startLines(t, c) != nil {
				t.Errorf("kept %+v, lines %v; want all as before: %+v", after, startLines(t, c), before)
			}
			if !reflect.DeepEqual(*l.runs, tc.runs) {
				t.Errorf("ran %q, want %q", *l.runs, tc.runs)
			}
		})
	}
}

// goneInPlain is unmapped whose client goes when todd asks for the plain run.
type goneInPlain struct {
	unmapped
	gone chan struct{}
}

func (g goneInPlain) TestCommand(limit time.Duration) []string {
	close(g.gone)
	return g.unmapped.TestCommand(limit)
}

// A check that is cancelled in the plain run makes no start, and nothing is
// written (#2097).
func TestBeforeOfAPlainRunCancelled(t *testing.T) {
	c := ownCache(t)
	root, repo := vcstest.Committed(t, calc(add))
	was{calc(sub), calc(sub)}.save(t, root)
	before := keptOf(root)
	l := goneInPlain{unmapped{cov: []string{"false"}, plain: []string{"echo", "pass test_add"}, runs: new([]string)}, make(chan struct{})}
	c.Done = l.gone

	got, started, problem := Before(runwire.Broker, runwire.Kept, repo, l, c, root)

	if started || problem == "" || !reflect.DeepEqual(got, judge.State{}) {
		t.Errorf("got %+v, started %v, problem %q; want only a problem", got, started, problem)
	}
	if after := keptOf(root); !reflect.DeepEqual(after, before) || startLines(t, c) != nil {
		t.Errorf("kept %+v, lines %v; want all as before: %+v", after, startLines(t, c), before)
	}
	if want := []string{"coverage", "plain"}; !reflect.DeepEqual(*l.runs, want) {
		t.Errorf("ran %q, want %q", *l.runs, want)
	}
}

// With toy itself, no map and then a repair: the first start has no map, and
// the next one has the map of the repaired tree (#2097).
func TestBeforeAfterAStartWithoutAMap(t *testing.T) {
	c := ownCache(t)
	root, repo := vcstest.Committed(t, with(add, unused))
	broken := unmapped{cov: []string{"false"}, plain: []string{"echo", "pass test_add"}, runs: new([]string)}
	if _, started, problem := Before(runwire.Broker, runwire.Kept, repo, broken, c, root); !started || problem != "" || keptOf(root).mapped {
		t.Fatalf("started %v, problem %q, mapped %v; want a start and no map", started, problem, keptOf(root).mapped)
	}
	fixture.WriteFile(t, filepath.Join(root, "more.toy"), repaired)

	got, started, problem := Before(runwire.Broker, runwire.Kept, repo, toy.Toy{}, c, root)

	if !started || problem != "" || got.Result != lang.Green {
		t.Errorf("got %+v, started %v, problem %q; want a start, green", got, started, problem)
	}
	if k := keptOf(root); !k.mapped || !maps.Equal(k.cov.Tree.Files, with(add, repaired).hashes()) {
		t.Errorf("map %+v (%v), want one of the disk", k.cov, k.mapped)
	}
}
