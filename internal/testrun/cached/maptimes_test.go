package cached

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun"
)

// timedRun is a run whose map says where its time went.
type timedRun struct{ times *lang.MapTimes }

func (r timedRun) Units(string, map[string]string, []lang.Unit) testrun.MapA {
	units := []lang.Unit{ran("TestAdd", 1)}
	return testrun.MapA{Map: lang.CoverageMap{Units: units, Packages: packages, Times: r.times}, Ran: units}
}

// The coverage map line says where the run's time went (#1511): the ms of
// each phase, and of each package's build and list; also where the run's map
// is merged into the kept one. An adapter that measures none adds nothing.
func TestCoverageMapLineSplitsTheRunsTime(t *testing.T) {
	times := &lang.MapTimes{Build: 3 * time.Second, Tests: 2 * time.Second, Sets: time.Second,
		Packages: []lang.PackageBuild{{Package: "p", Build: 2500 * time.Millisecond, List: 40 * time.Millisecond}}}
	split := `"build_ms":3000,"tests_ms":2000,"sets_ms":1000,"package_times":[{"package":"p","build_ms":2500,"list_ms":40}]`
	for _, c := range []struct {
		name  string
		kept  []covermap.Taken
		times *lang.MapTimes
		want  string
	}{
		{"full", nil, times, `{"cached":"full",` + split + `}`},
		{"stale", []covermap.Taken{{Tree: was, Map: wasMap}}, times, `{"by_test":1,"cached":"stale",` + split + `}`},
		{"not measured", nil, nil, `{"cached":"full"}`},
	} {
		t.Run(c.name, func(t *testing.T) {
			m, _ := asking(calc(1, "sub", "add2", "old"), timedRun{c.times}, &mapList{kept: c.kept})
			got := map[string]any{}
			m.Log = func(msg string, args ...any) {
				for i := 0; msg == "coverage map" && i < len(args); i += 2 {
					got[args[i].(string)] = args[i+1]
				}
			}
			m.Events = lined(m.Log)

			m.Map(testrun.MapQ{Root: "/root", Files: map[string]string{"f": "set"}})

			for _, k := range []string{"ms", "units", "total", "timed_out"} {
				delete(got, k)
			}
			b, err := json.Marshal(got)
			var g, w any
			if err != nil || json.Unmarshal(b, &g) != nil || json.Unmarshal([]byte(c.want), &w) != nil {
				t.Fatalf("line %v: %v", got, err)
			}
			if gs, ws := indented(g), indented(w); gs != ws {
				t.Errorf("line %s, want %s", gs, ws)
			}
		})
	}
}

// indented is v as JSON, its keys sorted.
func indented(v any) string {
	b, _ := json.MarshalIndent(v, "", " ") // read from JSON: cannot fail
	return string(b)
}
