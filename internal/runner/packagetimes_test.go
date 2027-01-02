package runner

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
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

	got := timesByPackage(t, timedToy{}, root, units)

	calc, sub := got["calc"], got["calc/sub"]
	if len(got) != 2 || calc.ExpectedMs != int64(3000) || calc.Actual == 0 || calc.Result != "pass" || calc.Limit != time.Minute {
		t.Errorf("calc: got %+v of %d packages, want expected 3000 ms, an actual time, pass, limit 1m0s", calc, len(got))
	}
	if sub.ExpectedMs != nil || sub.Actual == 0 || sub.Result != "fail" || sub.Limit != time.Minute {
		t.Errorf("sub: got %+v, want no expected time, an actual time, fail, limit 1m0s (its call's)", sub)
	}
	if got := timesByPackage(t, plain{timedToy{}}, root, units); len(got) != 0 {
		t.Errorf("a language without package times: got %v, want none", got)
	}
}
