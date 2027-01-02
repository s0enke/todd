package runner

import (
	"maps"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/testrun"
)

// A whole package's unit is answered by the stored passes of the tests the
// map has for it on the same tree (#415): the package built there and these
// tests passed; its stored fails say nothing of the package and are left
// out. Stored fails of all its tests are no answer, and a confirmation run
// (Q89) takes nothing. A named unit is left to run. A hit emits StoreHits.
func TestPackagesPassedTakesAStoredTestPass(t *testing.T) {
	cov := lang.CoverageMap{Units: []lang.Unit{{Package: "q", Test: "b"}, {Package: "p", Test: "a"}, {Package: "p", Test: "a/sub"}}}
	whole := lang.Unit{Package: "p"}
	named := lang.Unit{Package: "q", Test: "b"}
	for _, tc := range []struct {
		name    string
		stored  map[lang.UnitID]bool
		confirm bool
		passed  bool // p's whole unit is answered by its stored pass of a/sub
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
			c.Outcomes = &OutcomeCache{Lang: toytest.AskedUnits{}, Root: root}
			putResults(git.Adapter{}, c, nil, map[lang.UnitID]bool{{"q", "b"}: true}, "")
			putResults(git.Adapter{}, c, nil, tc.stored, "")
			c.Outcomes = &OutcomeCache{Lang: toytest.AskedUnits{}, Root: root} // the next check
			c.Confirm = tc.confirm
			var heard domaineventtest.Memory
			c.Events, c.Metrics = &heard, "" // no file that TODD_METRICS names

			a := Passes(git.Adapter{}, c).Passes(testrun.PassesQ{Root: root, Units: []lang.Unit{whole, named}, Tests: cov.Units})
			passed, rest := a.Passed, a.Rest

			wantPassed, want := map[lang.UnitID]bool{}, []lang.Unit{whole, named}
			if tc.passed {
				wantPassed, want = map[lang.UnitID]bool{{"p", "a/sub"}: true}, []lang.Unit{named}
			}
			hit := false
			for _, e := range heard.Events() {
				store := "another store"
				switch e := e.(type) {
				case domainevent.ToolRan: // the fingerprint: of no store
					continue
				case domainevent.StoreHits:
					store, hit = e.Store, true
				case domainevent.StoreMissOfTests:
					store = e.Store
				}
				if store != "package pass" {
					t.Errorf("heard %+v, want no event of another store", e)
				}
			}
			if !maps.Equal(passed, wantPassed) || !slices.EqualFunc(rest, want, func(a, b lang.Unit) bool { return a.Package == b.Package && a.Test == b.Test }) || hit != tc.passed {
				t.Errorf("passed %v, rest %v, store hit %v; want p passed %v, rest %v", passed, rest, hit, tc.passed, want)
			}
		})
	}
}
