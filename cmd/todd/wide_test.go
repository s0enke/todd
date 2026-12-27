package main

import (
	"testing"

	"github.com/s0enke/todd/internal/judge"
)

// mapLine is a check log line of a stale map run (runner's coverage map line).
const mapLine = `{"msg":"coverage map","cached":"stale","units":3239,"total":3290,"by_func":12,"by_dir":3227}` + "\n"

// An allow on red or amber whose map rerun was wide says why; a narrow one,
// one on green and a full map build say nothing (#1447). It says nothing of
// later checks (#1771). Its numbers are the map line's.
func TestWideHint(t *testing.T) {
	red := judge.Verdict{Verdict: "allow", Cause: "test-fails", After: "red"}
	for _, c := range []struct {
		name string
		v    judge.Verdict
		log  string
		want string
	}{
		{"wide on red", red, `{"msg":"tool run","ms":5}` + "\n" + mapLine,
			"todd: this check reran 3239 tests: declarations changed (by_dir: 3227 tests)."},
		{"wide on amber", judge.Verdict{Verdict: "allow", Cause: "amber", After: "amber/compile-error"}, mapLine,
			"todd: this check reran 3239 tests: declarations changed (by_dir: 3227 tests)."},
		{"by functions", red, `{"msg":"coverage map","cached":"stale","units":250,"by_func":250}` + "\n",
			"todd: this check reran 250 tests: functions changed (by_func: 250 tests)."},
		{"functions most", red, `{"msg":"coverage map","cached":"stale","units":255,"by_dir":5,"by_func":250}` + "\n",
			"todd: this check reran 255 tests: functions changed (by_func: 250 tests)."},
		{"unseen lines most", red, `{"msg":"coverage map","cached":"stale","units":312,"by_func":12,"by_unseen":300}` + "\n",
			"todd: this check reran 312 tests: lines changed (by_unseen: 300 tests)."},
		{"constants most", red, `{"msg":"coverage map","cached":"stale","units":250,"by_func":10,"by_decl":240}` + "\n",
			"todd: this check reran 250 tests: constants and types changed (by_decl: 240 tests)."},
		{"conversions most", red, `{"msg":"coverage map","cached":"stale","units":250,"by_decl":10,"by_conv":240}` + "\n",
			"todd: this check reran 250 tests: types converted to an interface changed (by_conv: 240 tests)."},
		{"data files most", red, `{"msg":"coverage map","cached":"stale","units":250,"by_func":10,"by_read":240}` + "\n",
			"todd: this check reran 250 tests: data files changed (by_read: 240 tests)."},
		{"a tie: the first cause", red, `{"msg":"coverage map","cached":"stale","units":400,"by_dir":200,"by_func":200}` + "\n",
			"todd: this check reran 400 tests: declarations changed (by_dir: 200 tests)."},
		{"changed tests only", red, `{"msg":"coverage map","cached":"stale","units":300,"by_test":300}` + "\n", ""},
		{"wide, but not by the named cause", red, `{"msg":"coverage map","cached":"stale","units":300,"by_test":299,"by_func":1}` + "\n", ""},
		{"the wider of two map runs", red, mapLine + `{"msg":"coverage map","cached":"stale","units":12,"by_func":12}` + "\n",
			"todd: this check reran 3239 tests: declarations changed (by_dir: 3227 tests)."},
		{"two map runs as wide: the first", red, `{"msg":"coverage map","cached":"stale","units":300,"by_func":300}` + "\n" + `{"msg":"coverage map","cached":"stale","units":300,"by_dir":300}` + "\n",
			"todd: this check reran 300 tests: functions changed (by_func: 300 tests)."},
		{"narrow", red, `{"msg":"coverage map","cached":"stale","units":199,"by_dir":199}` + "\n", ""},
		{"just wide", red, `{"msg":"coverage map","cached":"stale","units":200,"by_dir":200}` + "\n",
			"todd: this check reran 200 tests: declarations changed (by_dir: 200 tests)."},
		{"a torn last line", red, mapLine + `{"msg":"coverage ma`,
			"todd: this check reran 3239 tests: declarations changed (by_dir: 3227 tests)."},
		{"on green", judge.Verdict{Verdict: "allow", Cause: "refactor", After: "green"}, mapLine, ""},
		{"a full build", red, `{"msg":"coverage map","cached":"full","units":3290,"total":3290}` + "\n", ""},
		{"another line with units", red, mapLine + `{"msg":"tests","cached":"stale","units":5000}` + "\n",
			"todd: this check reran 3239 tests: declarations changed (by_dir: 3227 tests)."},
		{"a full build after", red, mapLine + `{"msg":"coverage map","cached":"full","units":3290,"total":3290,"by_func":3290}` + "\n",
			"todd: this check reran 3239 tests: declarations changed (by_dir: 3227 tests)."},
		{"no map run", red, `{"msg":"tool run","ms":5}` + "\n", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := wideHint(c.v, []byte(c.log))

			if got != c.want {
				t.Errorf("got\n%s\nwant\n%s", got, c.want)
			}
		})
	}
}
