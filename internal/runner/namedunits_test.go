package runner

import (
	"maps"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/toddignore"
)

// unitsNamed is askedNamed for NamedUnits' test.
type unitsNamed struct{ askedNamed }

// NamedUnits runs the tests of names as NamedResult does and returns each
// unit's result too (#1403), on a run and from the store.
func TestNamedUnits(t *testing.T) {
	t.Setenv("TODD_EXEC", "") // the tests run on the host
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\t:\n}\n"})
	k := unitsNamed{askedNamed{asked: filepath.Join(t.TempDir(), "asked")}}
	c := LoadConfig()
	c.Cache = t.TempDir()
	want := map[lang.UnitID]bool{{".", "a"}: true, {".", "stop_b"}: false}
	for _, run := range []string{"run", "stored"} {
		c.Outcomes = &OutcomeCache{Lang: k, Root: root}
		r, _, units, problem := NamedUnits(toddignore.VCS, k, c, root, nil, []string{"a", "stop_b"})
		if problem != "" || r != lang.Red || !maps.Equal(units, want) {
			t.Errorf("%s: got %v %v (problem %q), want red %v", run, r, units, problem, want)
		}
	}
}
