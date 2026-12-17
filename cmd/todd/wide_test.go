package main

import (
	"testing"

	"github.com/s0enke/todd/internal/judge"
)

// mapLine is a check log line of a stale map run (runner's coverage map line).
const mapLine = `{"msg":"coverage map","cached":"stale","units":3239,"total":3290,"by_func":12,"by_dir":3227}` + "\n"

// The first allow on red or amber since the last green whose map rerun was
// wide says why and how to end it; a later one, a narrow one, one on green
// and a full map build say nothing (#1447). Its numbers are the map line's.
func TestWideHint(t *testing.T) {
	red := judge.Verdict{Verdict: "allow", Cause: "test-fails", After: "red"}
	for _, c := range []struct {
		name  string
		v     judge.Verdict
		log   string
		first bool
		want  string
	}{
		{"first wide on red", red, `{"msg":"tool run","ms":5}` + "\n" + mapLine, true,
			"todd: this check reran 3239 tests: declarations changed since the last green (by_dir: 3227 tests), and every check reruns them until the tree is green again. Reach green next to stop it."},
		{"first wide on amber", judge.Verdict{Verdict: "allow", Cause: "amber", After: "amber/compile-error"}, mapLine, true,
			"todd: this check reran 3239 tests: declarations changed since the last green (by_dir: 3227 tests), and every check reruns them until the tree is green again. Reach green next to stop it."},
		{"by functions", red, `{"msg":"coverage map","cached":"stale","units":250,"by_func":250}` + "\n", true,
			"todd: this check reran 250 tests: functions changed since the last green (by_func: 250 tests), and every check reruns them until the tree is green again. Reach green next to stop it."},
		{"functions most", red, `{"msg":"coverage map","cached":"stale","units":255,"by_dir":5,"by_func":250}` + "\n", true,
			"todd: this check reran 255 tests: functions changed since the last green (by_func: 250 tests), and every check reruns them until the tree is green again. Reach green next to stop it."},
		{"unseen lines most", red, `{"msg":"coverage map","cached":"stale","units":312,"by_func":12,"by_unseen":300}` + "\n", true,
			"todd: this check reran 312 tests: lines changed since the last green (by_unseen: 300 tests), and every check reruns them until the tree is green again. Reach green next to stop it."},
		{"constants most", red, `{"msg":"coverage map","cached":"stale","units":250,"by_func":10,"by_decl":240}` + "\n", true,
			"todd: this check reran 250 tests: constants and types changed since the last green (by_decl: 240 tests), and every check reruns them until the tree is green again. Reach green next to stop it."},
		{"conversions most", red, `{"msg":"coverage map","cached":"stale","units":250,"by_decl":10,"by_conv":240}` + "\n", true,
			"todd: this check reran 250 tests: types converted to an interface changed since the last green (by_conv: 240 tests), and every check reruns them until the tree is green again. Reach green next to stop it."},
		{"a tie: the first cause", red, `{"msg":"coverage map","cached":"stale","units":400,"by_dir":200,"by_func":200}` + "\n", true,
			"todd: this check reran 400 tests: declarations changed since the last green (by_dir: 200 tests), and every check reruns them until the tree is green again. Reach green next to stop it."},
		{"changed tests only", red, `{"msg":"coverage map","cached":"stale","units":300,"by_test":300}` + "\n", true, ""},
		{"wide, but not by the named cause", red, `{"msg":"coverage map","cached":"stale","units":300,"by_test":299,"by_func":1}` + "\n", true, ""},
		{"the wider of two map runs", red, mapLine + `{"msg":"coverage map","cached":"stale","units":12,"by_func":12}` + "\n", true,
			"todd: this check reran 3239 tests: declarations changed since the last green (by_dir: 3227 tests), and every check reruns them until the tree is green again. Reach green next to stop it."},
		{"two map runs as wide: the first", red, `{"msg":"coverage map","cached":"stale","units":300,"by_func":300}` + "\n" + `{"msg":"coverage map","cached":"stale","units":300,"by_dir":300}` + "\n", true,
			"todd: this check reran 300 tests: functions changed since the last green (by_func: 300 tests), and every check reruns them until the tree is green again. Reach green next to stop it."},
		{"not the first", red, mapLine, false, ""},
		{"narrow", red, `{"msg":"coverage map","cached":"stale","units":199,"by_dir":199}` + "\n", true, ""},
		{"just wide", red, `{"msg":"coverage map","cached":"stale","units":200,"by_dir":200}` + "\n", true,
			"todd: this check reran 200 tests: declarations changed since the last green (by_dir: 200 tests), and every check reruns them until the tree is green again. Reach green next to stop it."},
		{"a torn last line", red, mapLine + `{"msg":"coverage ma`, true,
			"todd: this check reran 3239 tests: declarations changed since the last green (by_dir: 3227 tests), and every check reruns them until the tree is green again. Reach green next to stop it."},
		{"on green", judge.Verdict{Verdict: "allow", Cause: "refactor", After: "green"}, mapLine, true, ""},
		{"a full build", red, `{"msg":"coverage map","cached":"full","units":3290,"total":3290}` + "\n", true, ""},
		{"another line with units", red, mapLine + `{"msg":"tests","cached":"stale","units":5000}` + "\n", true,
			"todd: this check reran 3239 tests: declarations changed since the last green (by_dir: 3227 tests), and every check reruns them until the tree is green again. Reach green next to stop it."},
		{"a full build after", red, mapLine + `{"msg":"coverage map","cached":"full","units":3290,"total":3290,"by_func":3290}` + "\n", true,
			"todd: this check reran 3239 tests: declarations changed since the last green (by_dir: 3227 tests), and every check reruns them until the tree is green again. Reach green next to stop it."},
		{"no map run", red, `{"msg":"tool run","ms":5}` + "\n", true, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			asked := false
			first := func() bool { asked = true; return c.first }

			got := wideHint(c.v, []byte(c.log), first)

			if got != c.want {
				t.Errorf("got\n%s\nwant\n%s", got, c.want)
			}
			if c.want != "" && !asked {
				t.Error("hinted without asking whether it is the first")
			}
		})
	}
}

// Only a wide rerun on red or amber asks: it marks the phase (#1447).
func TestWideHintAsksOnlyWhenWide(t *testing.T) {
	asked := false
	first := func() bool { asked = true; return true }

	wideHint(judge.Verdict{Verdict: "allow", After: "red"}, []byte(`{"msg":"coverage map","cached":"stale","units":10,"by_func":10}`+"\n"), first)
	wideHint(judge.Verdict{Verdict: "allow", After: "green"}, []byte(mapLine), first)

	if asked {
		t.Error("a narrow or green check marked the red phase")
	}
}
