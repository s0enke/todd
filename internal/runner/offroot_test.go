package runner

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
)

// offRootUnits is toytest.AskedUnits for the off-root store test: its own type, so
// the shared fake stays as it is.
type offRootUnits struct{ toytest.AskedUnits }

// The store keys a run by the check's root (#1295): a units run in another
// root, as the copy of the last green lost since held runs in, neither
// stores its results for the check's tree nor takes the check's; a run in
// the check's root still takes what a run there stored.
func TestUnitsRunOffRootSkipsStore(t *testing.T) {
	ab := []lang.Unit{{Package: ".", Test: "a"}, {Package: ".", Test: "b"}}
	for _, tc := range []struct {
		name          string
		first, second bool // the run is in the other root
		asked         []string
	}{
		{"stored off root", true, false, []string{"a b", "a b"}},
		{"taken off root", false, true, []string{"a b", "a b"}},
		{"in the root", false, false, []string{"a b"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"}
			root := fixture.Committed(t, files)
			other := fixture.Committed(t, files)
			k := offRootUnits{toytest.AskedUnits{Asked: filepath.Join(t.TempDir(), "asked")}}
			c := LoadConfig()
			c.Cache = t.TempDir()
			in := func(off bool) string {
				if off {
					return other
				}
				return root
			}
			for _, off := range []bool{tc.first, tc.second} {
				c.Outcomes = &OutcomeCache{Lang: k, Root: root} // a check of root
				if _, _, _, problem := UnitsRunBy(git.Adapter{}, k, c, in(off), nil, ab); problem != "" {
					t.Fatal(problem)
				}
			}

			if asked := toytest.AskedLines(t, k.Asked); !slices.Equal(asked, tc.asked) {
				t.Errorf("asked %q, want %q", asked, tc.asked)
			}
		})
	}
}
