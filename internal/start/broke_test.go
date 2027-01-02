package start

import (
	"maps"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// breaking is toy whose coverage run gives those of the units in now that it
// is asked for. It notes in asked the units of its last run, nil: every unit,
// and lists no packages.
type breaking struct {
	toy.Toy
	now, asked *[]lang.Unit
}

func (b breaking) Units(_ time.Duration, only []lang.Unit) *lang.Analysis {
	*b.asked = only
	return &lang.Analysis{Argv: []string{"true"}}
}

func (b breaking) ParseUnits([]byte) (lang.CoverageMap, error) {
	m := lang.CoverageMap{Packages: map[string]string{".": "."}}
	for _, u := range *b.now {
		if *b.asked == nil || slices.ContainsFunc(*b.asked, func(a lang.Unit) bool { return covermap.Covers(a, u) }) {
			m.Units = append(m.Units, u)
		}
	}
	return m, nil
}

func (breaking) DepsCommand() []string { return []string{"true"} }

// A unit that broke by a panic or at its time limit makes the start amber,
// also beside a red test, and a panic counts before a time limit in any order
// of the units. One whose package failed outside a check leaves it red, with
// the cause (#2096).
func TestBeforeOfAUnitThatBroke(t *testing.T) {
	passed := lang.Unit{Package: ".", Test: "test_add"}
	red := lang.Unit{Package: ".", Test: "test_red", Failed: true}
	panics := lang.Unit{Package: ".", Test: "test_panics", Failed: true, Broke: "panic"}
	hangs := lang.Unit{Package: ".", Test: "test_hangs", Failed: true, Broke: "timeout"}
	exits := lang.Unit{Package: ".", Test: "test_exits", Failed: true, Broke: "package-failed"}
	for _, tc := range []struct {
		name   string
		units  []lang.Unit
		result lang.Result
		cause  string
	}{
		{"a panic", []lang.Unit{passed, panics}, lang.Amber, "panic"},
		{"a timeout", []lang.Unit{passed, hangs}, lang.Amber, "timeout"},
		{"a panic, then a red test", []lang.Unit{panics, red}, lang.Amber, "panic"},
		{"a red test, then a panic", []lang.Unit{red, panics}, lang.Amber, "panic"},
		{"a timeout, then a red test", []lang.Unit{hangs, red}, lang.Amber, "timeout"},
		{"a red test, then a timeout", []lang.Unit{red, hangs}, lang.Amber, "timeout"},
		{"a panic, then a timeout", []lang.Unit{panics, hangs}, lang.Amber, "panic"},
		{"a timeout, then a panic", []lang.Unit{hangs, panics}, lang.Amber, "panic"},
		{"a package that failed", []lang.Unit{passed, exits}, lang.Red, "package-failed"},
		{"a package that failed and a red test", []lang.Unit{exits, red}, lang.Red, "package-failed"},
		{"a package that failed and a panic", []lang.Unit{exits, panics}, lang.Amber, "panic"},
		{"a package that failed and a timeout", []lang.Unit{exits, hangs}, lang.Amber, "timeout"},
		{"only a red test", []lang.Unit{passed, red}, lang.Red, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := ownCache(t)
			root, repo := vcstest.Committed(t, calc(add))
			want := judge.State{Result: tc.result, Cause: tc.cause, Units: map[lang.UnitID]bool{}}
			for _, u := range tc.units {
				want.Units[lang.UnitID{u.Package, u.Test}] = !u.Failed
			}

			got, started, problem := Before(runwire.Broker, runwire.Kept, repo, breaking{now: &tc.units, asked: new([]lang.Unit)}, c, root)

			if !started || problem != "" || !reflect.DeepEqual(got, want) {
				t.Errorf("got %+v, started %v, problem %q; want a start: %+v", got, started, problem, want)
			}
		})
	}
}

// The cause of a unit that broke comes to the start through the kept map too:
// from a run of the stale units only, and again from the next start, which
// runs the broken unit once more. After the repair it is gone (#2096).
func TestBeforeOfAUnitThatBrokeInAStaleRun(t *testing.T) {
	const moreTest = ". ./more.toy\ntest_more() {\n\t[ -n \"$(more)\" ]\n}\n"
	disk := func(prod, more string) files {
		fs := with(prod, more)
		fs["more_test.toy"] = moreTest
		return fs
	}
	ofAdd := lang.Unit{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}}}
	ofMore := lang.Unit{Package: ".", Test: "test_more", Ran: []lang.Block{{File: "more.toy", From: 2, To: 2}}}
	broken := ofMore
	broken.Failed, broken.Broke = true, "panic"
	c := ownCache(t)
	root, repo := vcstest.Committed(t, disk(add, unused))
	var now, asked []lang.Unit
	for _, step := range []struct {
		name   string
		disk   files
		now    []lang.Unit
		asked  []string // nil: every unit
		result lang.Result
		cause  string
	}{
		{"all pass", disk(add, unused), []lang.Unit{ofAdd, ofMore}, nil, lang.Green, ""},
		{"a change makes one panic", disk(add, repaired), []lang.Unit{ofAdd, broken}, []string{"test_more"}, lang.Amber, "panic"},
		{"a change elsewhere", disk(sub, repaired), []lang.Unit{ofAdd, broken}, []string{"test_add", "test_more"}, lang.Amber, "panic"},
		{"the repair", disk(sub, unused), []lang.Unit{ofAdd, ofMore}, []string{"test_more"}, lang.Green, ""},
	} {
		fixture.WriteFiles(t, root, step.disk)
		now = step.now

		got, started, problem := Before(runwire.Broker, runwire.Kept, repo, breaking{now: &now, asked: &asked}, c, root)

		if !started || problem != "" || got.Result != step.result || got.Cause != step.cause {
			t.Errorf("%s: got %+v, started %v, problem %q; want a start: %v %q", step.name, got, started, problem, step.result, step.cause)
		}
		names := map[string]bool{}
		for _, u := range asked {
			names[u.Test] = true
		}
		if ran := slices.Sorted(maps.Keys(names)); !slices.Equal(ran, step.asked) {
			t.Errorf("%s: ran %q, want %q", step.name, ran, step.asked)
		}
	}
}
