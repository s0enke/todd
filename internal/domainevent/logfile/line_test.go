package logfile

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
)

// The line of each domain event: its name and its fields, all of them, in
// their order. The readers of the metrics file depend on them (#1874).
func TestEventLine(t *testing.T) {
	for name, c := range map[string]struct {
		event domainevent.Event
		want  string
	}{
		"a mutant needed pass two": {
			domainevent.MutantNeededPassTwo{File: "a.go", Line: 7, Mutator: "branch/if", ID: "m1", Units: 3, Survived: true, Package: "m/a", Test: "TestA", Took: 1500 * time.Millisecond},
			`["pass 2 mutant","file","a.go","line",7,"mutator","branch/if","id","m1","units",3,"survived",true,"package","m/a","test","TestA","ms",1500]`,
		},
		"a key of the detection map is not used": {
			domainevent.DetectionMapKeyNotUsed{Key: "reach", Package: "calc", Function: "add", Mutant: "m1", Why: "no record"},
			`["reach key not used","package","calc","function","add","mutant","m1","why","no record"]`,
		},
		"no answer of the detection map holds": {
			domainevent.DetectionMapMissed{Key: "tree", Argv: []string{"map", "calc"}},
			`["store miss","store","map pass one","key","tree","argv",["map","calc"]]`,
		},
		"a map run of every unit, without times": {
			domainevent.CoverageMapRan{Took: 20 * time.Millisecond, Kind: domainevent.MapFull, Units: 3, Total: 3},
			`["coverage map","ms",20,"cached","full","units",3,"total",3,"timed_out",false]`,
		},
		"a map run of the stale units, with each cause": {
			domainevent.CoverageMapRan{
				Took: 20 * time.Millisecond, Kind: domainevent.MapStale, Units: 12, Total: 99,
				ByFunc: 1, ByDir: 2, ByTest: 3, ByRead: 4, ByUnseen: 5, ByDecl: 6, ByConv: 7, ByLink: 8, WholePkgs: 9, ByFailed: 10,
				OrderBuilds: 11, OrderTook: 1200 * time.Millisecond,
			},
			`["coverage map","ms",20,"cached","stale","units",12,"total",99,"timed_out",false,` +
				`"by_func",1,"by_dir",2,"by_test",3,"by_read",4,"by_unseen",5,"by_decl",6,"by_conv",7,"by_link",8,"whole_pkgs",9,"by_failed",10,` +
				`"order_builds",11,"order_ms",1200]`,
		},
		"a kept map with an order built in no time": {
			domainevent.CoverageMapRan{Kind: domainevent.MapKept, Total: 2, OrderBuilds: 1},
			`["coverage map","ms",0,"cached","kept","units",0,"total",2,"timed_out",false,"order_builds",1,"order_ms",0]`,
		},
		"a tree that could not be read": {
			domainevent.CoverageMapRan{Kind: domainevent.MapUnread, Problem: "no scan"},
			`["coverage map","ms",0,"cached","unread","units",0,"total",0,"timed_out",false,"problem","no scan"]`,
		},
		"a failed run of the stale units": {
			domainevent.CoverageMapRan{Kind: domainevent.MapStale, TimedOut: true, Problem: "killed", ByFunc: 1},
			`["coverage map","ms",0,"cached","stale","units",0,"total",0,"timed_out",true,"problem","killed","by_func",1]`,
		},
		"a map run with its times": {
			domainevent.CoverageMapRan{Kind: domainevent.MapFull, Units: 1, Total: 1, Times: &domainevent.MapTimes{
				Build: time.Second, Tests: 2 * time.Second, Sets: 3 * time.Second,
				Packages: []domainevent.PackageTime{{Package: "m/a", Build: 4 * time.Second, List: 5 * time.Second}},
			}},
			`["coverage map","ms",0,"cached","full","units",1,"total",1,"timed_out",false,` +
				`"build_ms",1000,"tests_ms",2000,"sets_ms",3000,"package_times",[{"package":"m/a","build_ms":4000,"list_ms":5000}]]`,
		},
		"a map run with times of zero": {
			domainevent.CoverageMapRan{Kind: domainevent.MapFull, Times: &domainevent.MapTimes{}},
			`["coverage map","ms",0,"cached","full","units",0,"total",0,"timed_out",false,"build_ms",0,"tests_ms",0,"sets_ms",0,"package_times",null]`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			msg, args := EventLine(c.event)

			got, err := json.Marshal(append([]any{msg}, args...))
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != c.want {
				t.Errorf("line %s\nwant %s", got, c.want)
			}
		})
	}
}

// unlined is an event that has no line.
type unlined struct{ domainevent.Event }

// An event type with no line is a programming error: the panic names it.
func TestEventLinePanicsOnAnEventWithNoLine(t *testing.T) {
	defer func() {
		said, _ := recover().(string)
		if !strings.Contains(said, "logfile.unlined") {
			t.Errorf("panic %q, want one that names logfile.unlined", said)
		}
	}()

	EventLine(unlined{})
}
