package runner

import (
	"maps"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
)

// A whole package's unit takes a pass from the store if a test of it the
// map has passed on the same tree (#415): the package built there and a
// test of it passed. Stored fails of all its tests are no pass, and a
// confirmation run (Q89) takes nothing. A named unit is left to run. A
// hit writes a "store hit" line.
func TestPackagesPassedTakesAStoredTestPass(t *testing.T) {
	cov := lang.CoverageMap{Units: []lang.Unit{{Package: "p", Test: "a"}, {Package: "p", Test: "a/sub"}, {Package: "q", Test: "b"}}}
	whole := lang.Unit{Package: "p"}
	named := lang.Unit{Package: "q", Test: "b"}
	for _, tc := range []struct {
		name    string
		stored  map[lang.UnitID]bool
		confirm bool
		passed  bool // p's whole unit takes a pass
	}{
		{"a subtest passed", map[lang.UnitID]bool{{"p", "a"}: false, {"p", "a/sub"}: true}, false, true},
		{"none stored", nil, false, false},
		{"all failed", map[lang.UnitID]bool{{"p", "a"}: false, {"p", "a/sub"}: false}, false, false},
		{"a confirmation run", map[lang.UnitID]bool{{"p", "a"}: true}, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
			c := LoadConfig()
			c.Cache = t.TempDir()
			c.Outcomes = &OutcomeCache{Lang: askedUnits{}, Root: root}
			putResults(c, nil, map[lang.UnitID]bool{{"q", "b"}: true}, "")
			putResults(c, nil, tc.stored, "")
			c.Outcomes = &OutcomeCache{Lang: askedUnits{}, Root: root} // the next check
			c.Confirm = tc.confirm
			c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

			passed, rest := PackagesPassed(c, nil, []lang.Unit{whole, named}, cov)

			wantPassed, want := map[lang.UnitID]bool{}, []lang.Unit{whole, named}
			if tc.passed {
				wantPassed, want = map[lang.UnitID]bool{{"p", ""}: true}, []lang.Unit{named}
			}
			hit := slices.ContainsFunc(records(t, c.Metrics), func(rec map[string]any) bool { return rec["msg"] == "store hit" && rec["store"] == "package pass" })
			if !maps.Equal(passed, wantPassed) || !slices.EqualFunc(rest, want, func(a, b lang.Unit) bool { return a.Package == b.Package && a.Test == b.Test }) || hit != tc.passed {
				t.Errorf("passed %v, rest %v, store hit %v; want p passed %v, rest %v", passed, rest, hit, tc.passed, want)
			}
		})
	}
}
