package runner

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
)

// Every units run logs each package's time next to its units' time in the
// coverage map and the run's limit (#515, Q83): the data a limit per go
// test call is to be picked from. A package with a unit the map has not
// timed has no expected time. A language that cannot time packages logs
// none.
func TestUnitsRunLogsPackageTimes(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"go.mod":          "module example.com/calc\n\ngo 1.24\n",
		"calc_test.go":    "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {}\n\nfunc TestMul(t *testing.T) {}\n",
		"sub/sub_test.go": "package sub\n\nimport \"testing\"\n\nfunc TestSub(t *testing.T) { t.Fatal(\"no\") }\n\nfunc TestDiv(t *testing.T) {}\n",
	})
	units := []lang.Unit{
		{Package: "example.com/calc", Test: "TestAdd", Elapsed: 2 * time.Second},
		{Package: "example.com/calc", Test: "TestMul", Elapsed: time.Second},
		{Package: "example.com/calc/sub", Test: "TestSub"},
		{Package: "example.com/calc/sub", Test: "TestDiv", Elapsed: time.Second},
	}

	got := packageTimeLines(t, golang.Go{}, root, units)

	calc, sub := got["example.com/calc"], got["example.com/calc/sub"]
	if len(got) != 2 || calc.Expected == nil || *calc.Expected != 3000 || calc.Actual == nil || calc.Result != "pass" || calc.Limit != "1m0s" {
		t.Errorf("calc: got %+v of %d lines, want expected 3000 ms, an actual time, pass, limit 1m0s", calc, len(got))
	}
	if sub.Expected != nil || sub.Actual == nil || sub.Result != "fail" || sub.Limit != "1m0s" {
		t.Errorf("sub: got %+v, want no expected time, an actual time, fail, limit 1m0s (its go test call's)", sub)
	}
	if got := packageTimeLines(t, plain{golang.Go{}}, root, units); len(got) != 0 {
		t.Errorf("a language without package times: got %v, want no lines", got)
	}
}

// packageTimeLine is a "package time" metrics line.
type packageTimeLine struct {
	Package, Result, Limit string
	Expected               *int64 `json:"expected_ms"`
	Actual                 *int64 `json:"actual_ms"`
}

// packageTimeLines runs units of root in l with a 1m limit and returns its
// "package time" lines by package.
func packageTimeLines(t *testing.T, l lang.Language, root string, units []lang.Unit) map[string]packageTimeLine {
	t.Helper()
	c := LoadConfig()
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")
	c.UnitTimeout = time.Minute
	if _, _, _, problem := UnitsRun(l, c, root, nil, units); problem != "" {
		t.Fatal(problem)
	}
	b, err := os.ReadFile(c.Metrics)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]packageTimeLine{}
	for d := json.NewDecoder(bytes.NewReader(b)); d.More(); {
		var rec struct {
			Msg string
			packageTimeLine
		}
		if err := d.Decode(&rec); err != nil {
			t.Fatal(err)
		}
		if rec.Msg == "package time" {
			got[rec.Package] = rec.packageTimeLine
		}
	}
	return got
}
