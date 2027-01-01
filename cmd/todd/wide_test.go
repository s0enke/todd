package main

import (
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/judge"
)

// mapRun is the event of a wide stale map run.
var mapRun = domainevent.CoverageMapRan{Kind: domainevent.MapStale, Units: 3239, Total: 3290, ByFunc: 12, ByDir: 3227}

// An allow on red or amber whose map rerun was wide says why; a narrow one,
// one on green and a full map build say nothing (#1447). It says nothing of
// later checks (#1771). Its numbers are those of the map run's event (#1874).
func TestWideHint(t *testing.T) {
	red := judge.Verdict{Verdict: "allow", Cause: "test-fails", After: "red"}
	type ran = domainevent.CoverageMapRan
	const stale, full = domainevent.MapStale, domainevent.MapFull
	for _, c := range []struct {
		name   string
		v      judge.Verdict
		events []domainevent.Event
		want   string
	}{
		{"wide on red", red, []domainevent.Event{otherKind{}, mapRun},
			"todd: this check reran 3239 tests: declarations changed (by_dir: 3227 tests)."},
		{"wide on amber", judge.Verdict{Verdict: "allow", Cause: "amber", After: "amber/compile-error"}, []domainevent.Event{mapRun},
			"todd: this check reran 3239 tests: declarations changed (by_dir: 3227 tests)."},
		{"by functions", red, []domainevent.Event{ran{Kind: stale, Units: 250, ByFunc: 250}},
			"todd: this check reran 250 tests: functions changed (by_func: 250 tests)."},
		{"functions most", red, []domainevent.Event{ran{Kind: stale, Units: 255, ByDir: 5, ByFunc: 250}},
			"todd: this check reran 255 tests: functions changed (by_func: 250 tests)."},
		{"unseen lines most", red, []domainevent.Event{ran{Kind: stale, Units: 312, ByFunc: 12, ByUnseen: 300}},
			"todd: this check reran 312 tests: lines changed (by_unseen: 300 tests)."},
		{"constants most", red, []domainevent.Event{ran{Kind: stale, Units: 250, ByFunc: 10, ByDecl: 240}},
			"todd: this check reran 250 tests: constants and types changed (by_decl: 240 tests)."},
		{"conversions most", red, []domainevent.Event{ran{Kind: stale, Units: 250, ByDecl: 10, ByConv: 240}},
			"todd: this check reran 250 tests: types converted to an interface changed (by_conv: 240 tests)."},
		{"data files most", red, []domainevent.Event{ran{Kind: stale, Units: 250, ByFunc: 10, ByRead: 240}},
			"todd: this check reran 250 tests: data files changed (by_read: 240 tests)."},
		{"a tie: the first cause", red, []domainevent.Event{ran{Kind: stale, Units: 400, ByDir: 200, ByFunc: 200}},
			"todd: this check reran 400 tests: declarations changed (by_dir: 200 tests)."},
		{"changed tests only", red, []domainevent.Event{ran{Kind: stale, Units: 300, ByTest: 300}}, ""},
		{"wide, but not by the named cause", red, []domainevent.Event{ran{Kind: stale, Units: 300, ByTest: 299, ByFunc: 1}}, ""},
		{"the wider of two map runs", red, []domainevent.Event{mapRun, ran{Kind: stale, Units: 12, ByFunc: 12}},
			"todd: this check reran 3239 tests: declarations changed (by_dir: 3227 tests)."},
		{"two map runs as wide: the first", red, []domainevent.Event{ran{Kind: stale, Units: 300, ByFunc: 300}, ran{Kind: stale, Units: 300, ByDir: 300}},
			"todd: this check reran 300 tests: functions changed (by_func: 300 tests)."},
		{"narrow", red, []domainevent.Event{ran{Kind: stale, Units: 199, ByDir: 199}}, ""},
		{"just wide", red, []domainevent.Event{ran{Kind: stale, Units: 200, ByDir: 200}},
			"todd: this check reran 200 tests: declarations changed (by_dir: 200 tests)."},
		{"on green", judge.Verdict{Verdict: "allow", Cause: "refactor", After: "green"}, []domainevent.Event{mapRun}, ""},
		{"a full build", red, []domainevent.Event{ran{Kind: full, Units: 3290, Total: 3290}}, ""},
		{"another event with units", red, []domainevent.Event{mapRun, otherKind{ran{Kind: stale, Units: 5000, ByFunc: 5000}}},
			"todd: this check reran 3239 tests: declarations changed (by_dir: 3227 tests)."},
		{"a full build after", red, []domainevent.Event{mapRun, ran{Kind: full, Units: 3290, Total: 3290, ByFunc: 3290}},
			"todd: this check reran 3239 tests: declarations changed (by_dir: 3227 tests)."},
		{"no map run", red, []domainevent.Event{otherKind{}, pass2("a/a.go", 3, "a", "", "", 1000)}, ""},
		{"no event", red, nil, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := wideHint(c.v, c.events)

			if got != c.want {
				t.Errorf("got\n%s\nwant\n%s", got, c.want)
			}
		})
	}
}
