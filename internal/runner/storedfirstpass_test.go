package runner

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
)

// askedFirstPass is askedUnits with a run that stops at the first passing
// package (lang.FirstPass): it asks for first_<package> after its units.
type askedFirstPass struct{ toytest.AskedUnits }

func (k askedFirstPass) FirstPassCommand(limit func([]lang.Unit) time.Duration, units, first []lang.Unit) []string {
	argv := k.UnitsCommand(limit, units)
	for _, u := range first {
		argv = append(argv, "first_"+u.Package)
	}
	return argv
}

// A units run whose named units each have a stored result still runs its
// FirstPass packages (#418): the store holds no result for them.
func TestUnitsRunStoredRunsFirstPass(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	k := askedFirstPass{toytest.AskedUnits{Asked: filepath.Join(t.TempDir(), "asked")}}
	ab := []lang.Unit{{Package: ".", Test: "a"}, {Package: ".", Test: "b"}}
	c := LoadConfig()
	c.Cache = t.TempDir()
	c.Outcomes = &OutcomeCache{Lang: k, Root: root}
	if _, _, _, problem := UnitsRun(k, c, root, nil, ab); problem != "" {
		t.Fatal(problem)
	}
	before := toytest.AskedLines(t, k.Asked)
	c.Outcomes = &OutcomeCache{Lang: k, Root: root} // the next check
	c.FirstPass = []lang.Unit{{Package: "q"}}

	_, _, _, problem := UnitsRun(k, c, root, nil, ab)

	if asked := toytest.AskedLines(t, k.Asked)[len(before):]; problem != "" || !slices.Equal(asked, []string{"first_q"}) {
		t.Errorf("asked %q, problem %q; want first_q asked", asked, problem)
	}
}
