package runner

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// timedToy is toy that times its packages (lang.PackageTimer) as Go's
// runs do: one call per package, each handed its limit, and a "package
// <package> <pass|fail> <ms>" record of each. A package fails if one of
// its tests is named *_fails.
type timedToy struct{ toy.Toy }

func (timedToy) UnitsCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	of := map[string][]lang.Unit{}
	for _, u := range units {
		of[u.Package] = append(of[u.Package], u)
	}
	records := ""
	for _, pkg := range slices.Sorted(maps.Keys(of)) {
		limit(of[pkg])
		result := "pass"
		for _, u := range of[pkg] {
			if strings.HasSuffix(u.Test, "_fails") {
				result = "fail"
			}
		}
		records += "package " + pkg + " " + result + " 5\n"
	}
	return []string{"printf", "%s", records}
}

func (timedToy) PackageTimes(stdout []byte) map[string]lang.PackageTime {
	out := map[string]lang.PackageTime{}
	for line := range strings.Lines(string(stdout)) {
		var pkg, result string
		var ms int
		if n, _ := fmt.Sscanf(line, "package %s %s %d", &pkg, &result, &ms); n == 3 {
			out[pkg] = lang.PackageTime{Elapsed: time.Duration(ms) * time.Millisecond, Passed: result == "pass"}
		}
	}
	return out
}

// Every units run logs each package's time next to its units' time in the
// coverage map and the run's limit (#515, Q83): the data a limit per go
// test call is to be picked from. A package with a unit the map has not
// timed has no expected time. A language that cannot time packages logs
// none.
func TestUnitsRunLogsPackageTimes(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	units := []lang.Unit{
		{Package: "calc", Test: "test_add", Elapsed: 2 * time.Second},
		{Package: "calc", Test: "test_mul", Elapsed: time.Second},
		{Package: "calc/sub", Test: "test_sub_fails"},
		{Package: "calc/sub", Test: "test_div", Elapsed: time.Second},
	}

	got := packageTimeLines(t, timedToy{}, root, units)

	calc, sub := got["calc"], got["calc/sub"]
	if len(got) != 2 || calc.Expected == nil || *calc.Expected != 3000 || calc.Actual == nil || calc.Result != "pass" || calc.Limit != "1m0s" {
		t.Errorf("calc: got %+v of %d lines, want expected 3000 ms, an actual time, pass, limit 1m0s", calc, len(got))
	}
	if sub.Expected != nil || sub.Actual == nil || sub.Result != "fail" || sub.Limit != "1m0s" {
		t.Errorf("sub: got %+v, want no expected time, an actual time, fail, limit 1m0s (its call's)", sub)
	}
	if got := packageTimeLines(t, plain{timedToy{}}, root, units); len(got) != 0 {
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
	if _, _, _, problem := UnitsRunBy(git.Adapter{}, l, c, root, nil, units); problem != "" {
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
