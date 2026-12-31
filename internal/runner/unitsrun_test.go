package runner

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/testrun"
)

// asksFirst is toytest.AskedUnits with a run that stops at the first passing
// package (lang.FirstPass): it asks for first_<package> after its units.
type asksFirst struct{ toytest.AskedUnits }

func (k asksFirst) FirstPassCommand(limit func([]lang.Unit) time.Duration, units, first []lang.Unit) []string {
	argv := k.UnitsCommand(limit, units)
	for _, u := range first {
		argv = append(argv, "first_"+u.Package)
	}
	return argv
}

// A units run runs the first-pass units of its question after its units
// (#418), also when each of its units has a stored result: the store holds
// none for them. Without any, a run of stored units runs nothing.
func TestUnitsRunRunsTheFirstPassUnitsOfItsQuestion(t *testing.T) {
	ab := []lang.Unit{{Package: ".", Test: "a"}, {Package: ".", Test: "b"}}
	first := []lang.Unit{{Package: "q"}}
	for _, tc := range []struct {
		name   string
		stored bool
		first  []lang.Unit
		asked  []string // one line per run
	}{
		{"none stored", false, first, []string{"a b first_q"}},
		{"each stored", true, first, []string{"first_q"}},
		{"each stored, no first-pass units", true, nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
			k := asksFirst{toytest.AskedUnits{Asked: filepath.Join(t.TempDir(), "asked")}}
			c := LoadConfig()
			c.Cache = t.TempDir()
			c.Outcomes = &OutcomeCache{Lang: k, Root: root}
			if tc.stored {
				putResults(git.Adapter{}, c, nil, map[lang.UnitID]bool{{".", "a"}: true, {".", "b"}: true}, "")
			}

			a := UnitsRun(git.Adapter{}, k, c, testrun.UnitsQ{Root: root, Units: ab, First: tc.first})

			if asked := toytest.AskedLines(t, k.Asked); a.Problem != "" || a.Result != lang.Green || !slices.Equal(asked, tc.asked) {
				t.Errorf("asked %q, answer %+v; want a green run that asked %q", asked, a, tc.asked)
			}
		})
	}
}

// A question with an empty list of units runs its first-pass units alone:
// FirstPassOrder gives such a list if each unit is a whole package with
// tests in the map. Only a nil list is every test, by the test command,
// which asks for no unit.
func TestUnitsRunOfNoUnitsRunsTheFirstPassUnitsAlone(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	k := asksFirst{toytest.AskedUnits{Asked: filepath.Join(t.TempDir(), "asked")}}

	a := UnitsRun(git.Adapter{}, k, LoadConfig(), testrun.UnitsQ{Root: root, Units: []lang.Unit{}, First: []lang.Unit{{Package: "q"}}})

	if asked := toytest.AskedLines(t, k.Asked); a.Problem != "" || !slices.Equal(asked, []string{"first_q"}) {
		t.Errorf("asked %q, problem %q; want first_q asked", asked, a.Problem)
	}
}
