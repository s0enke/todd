package cached

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/outcomes"
	"github.com/s0enke/todd/internal/testrun"
)

// A whole package is answered by the stored passes of its mapped tests on the
// same tree (#415): the package built there and these tests passed. A stored
// fail is no pass. A package with no stored pass and a named unit are left to
// run, and so is each unit of a confirmation run (Q89) and of another root's
// tree (#1295). A question that looked for a package logs one line: a hit,
// with one hit for each package, or a miss (#698). The keys are spelled out:
// stores in use hold them.
func TestPackagePassesAreStoredPassesOfMappedTests(t *testing.T) {
	t.Parallel()
	tree := map[string]string{"calc.toy": "sub\n"}
	mapped := append(unitsOf("p", "a", "b", "b/x"), append(unitsOf("q", "c"), append(unitsOf("r", "d"), unitsOf("s", "")...)...)...)
	named := lang.Unit{Package: "p", Test: "a"}
	p, q, r, s := lang.Unit{Package: "p"}, lang.Unit{Package: "q"}, lang.Unit{Package: "r"}, lang.Unit{Package: "s"}
	passesOfP := map[lang.UnitID]bool{{"p", "a"}: true, {"p", "b/x"}: true}
	none := map[lang.UnitID]bool{}
	for _, tc := range []struct {
		name   string
		change func(*Check, *testrun.PassesQ)
		units  []lang.Unit
		passed map[lang.UnitID]bool
		rest   []lang.Unit
		lines  []string
	}{
		{"a stored pass", nil, []lang.Unit{p}, passesOfP, []lang.Unit{},
			[]string{"store hit [store package pass hits 1 runs 0 own_clone 1]"}},
		{"a stored pass and units left to run", nil, []lang.Unit{named, p, q, r}, map[lang.UnitID]bool{{"p", "a"}: true, {"p", "b/x"}: true, {"r", "d"}: true}, []lang.Unit{named, q},
			[]string{"store hit [store package pass hits 2 runs 2 own_clone 2]"}},
		{"only a stored fail", nil, []lang.Unit{q}, none, []lang.Unit{q},
			[]string{"store miss [store package pass runs 1]"}},
		{"only the package's own unit stored", nil, []lang.Unit{s}, none, []lang.Unit{s},
			[]string{"store miss [store package pass runs 1]"}},
		{"no mapped test", func(_ *Check, q *testrun.PassesQ) { q.Tests = nil }, []lang.Unit{p, named}, none, []lang.Unit{p, named},
			[]string{"store miss [store package pass runs 2]"}},
		{"another tree", func(_ *Check, q *testrun.PassesQ) { q.Files = nil }, []lang.Unit{p}, none, []lang.Unit{p},
			[]string{"store miss [store package pass runs 1]"}},
		{"a named unit", nil, []lang.Unit{named}, none, []lang.Unit{named}, nil},
		{"no unit", nil, nil, none, nil, nil},
		{"a confirmation run", func(c *Check, _ *testrun.PassesQ) { c.Confirm = true }, []lang.Unit{p}, none, []lang.Unit{p}, nil},
		{"another root", func(_ *Check, q *testrun.PassesQ) { q.Root = "/elsewhere" }, []lang.Unit{p}, none, []lang.Unit{p}, nil},
		{"no store", func(c *Check, _ *testrun.PassesQ) { c.Store = nil }, []lang.Unit{p}, none, []lang.Unit{p}, nil},
		{"a store that did not start", func(c *Check, _ *testrun.PassesQ) { c.Store = func() *outcomes.Check { return nil } }, []lang.Unit{p}, none, []lang.Unit{p}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c, lines := checkOf(t)
			for id, passed := range map[lang.UnitID]bool{{"p", "a"}: true, {"p", "b"}: false, {"p", "b/x"}: true, {"q", "c"}: false, {"r", "d"}: true, {"s", ""}: true} {
				c.Store().Put(tree, argv("whole-tests", id[0], id[1]), outcome(id, passed))
			}
			asked := testrun.PassesQ{Root: c.Root, Files: tree, Units: tc.units, Tests: mapped}
			if tc.change != nil {
				tc.change(&c, &asked)
			}

			a := PackagePasses{Check: c}.Passes(asked)

			if want := (testrun.PassesA{Passed: tc.passed, Rest: tc.rest}); !reflect.DeepEqual(a, want) {
				t.Errorf("answered %#v, want %#v", a, want)
			}
			if !reflect.DeepEqual(*lines, tc.lines) {
				t.Errorf("logged %q, want %q", *lines, tc.lines)
			}
		})
	}
}
