package golang

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// The map says where its run's time went, as the units helper wrote it
// (#1511). The times are the run's: a map kept on disk has none.
func TestParseUnitsReadsTheRunsTimes(t *testing.T) {
	m, err := Go{}.ParseUnits([]byte(`{"Units":[{"Package":"example.com/calc","Test":"TestAdd"}],"Packages":{"example.com/calc":"calc"},` +
		`"Times":{"Build":3000000000,"Tests":2000000000,"Sets":1000000000,"Packages":[{"Package":"example.com/calc","Build":2500000000,"List":500000000}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	want := &lang.MapTimes{Build: 3 * time.Second, Tests: 2 * time.Second, Sets: time.Second,
		Packages: []lang.PackageBuild{{Package: "example.com/calc", Build: 2500 * time.Millisecond, List: 500 * time.Millisecond}}}
	if !reflect.DeepEqual(m.Times, want) {
		t.Errorf("times %+v, want %+v", m.Times, want)
	}
	if len(m.Units) != 1 || m.Packages["example.com/calc"] != "calc" {
		t.Errorf("map %+v, want its unit and its package too", m)
	}
	if b, err := json.Marshal(m); err != nil || strings.Contains(string(b), "Times") {
		t.Errorf("kept as %s, %v; want no times", b, err)
	}
}
