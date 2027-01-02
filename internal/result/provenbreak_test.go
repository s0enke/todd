package result

import (
	"maps"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// A retry that breaks a test the proven map carries as passed is red (Q140):
// the first edit leaves add alone, so its proven map has test_add's result
// from the last green. The retry mends mul and breaks add: add differs from
// the proven map's own tree, so test_add runs again and fails.
func TestRetryBreaksATestTheProvenMapCarries(t *testing.T) {
	const (
		test  = ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_sub() {\n\t[ \"$(sub 5 3)\" = 2 ]\n}\ntest_mul() {\n\t[ \"$(mul 2 3)\" = 6 ]\n}\n"
		calc  = "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\nmul() {\n\techo $(($1 * $2))\n}\n"
		first = "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $((0 - $2 + $1))\n}\nmul() {\n\techo $(($2 + $1))\n}\n"
		retry = "add() {\n\techo $(($1 * $2))\n}\nsub() {\n\techo $((0 - $2 + $1))\n}\nmul() {\n\techo $(($2 * $1))\n}\n"
	)
	for _, c := range []struct {
		name  string
		check check
	}{{"on green", onGreen}, {"on red", onRed}} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("HOME", t.TempDir()) // macOS: os.UserCacheDir does not read XDG_CACHE_HOME
			root := fixture.Committed(t, map[string]string{"calc.toy": calc, "calc_test.toy": test})
			l := toy.Toy{}
			base.Of(git.Adapter{}, l, root) // T0 (#560)
			if m, timedOut := HeadMap(runwire.Kept, git.Adapter{}, l, config(), root); timedOut || len(m.Units) != 3 {
				t.Fatalf("the map of HEAD has %v, timed out %v; want 3 units", m.Units, timedOut)
			}
			conf := config()
			heard := hear(&conf)

			for _, edit := range []struct {
				content string
				units   map[lang.UnitID]bool // whether each unit that ran passed
				choice  domainevent.AffectedUnitsChosen
			}{
				{first, map[lang.UnitID]bool{{".", "test_sub"}: true, {".", "test_mul"}: false},
					domainevent.AffectedUnitsChosen{Gate: "open", Picked: "last-green", LastGreen: 2, Proven: []int{}}},
				{retry, map[lang.UnitID]bool{{".", "test_add"}: false, {".", "test_mul"}: true},
					domainevent.AffectedUnitsChosen{Gate: "open", Picked: "proven", LastGreen: 3, Proven: []int{2}}},
			} {
				s, problem := c.check(l, conf, root, map[string]string{"calc.toy": edit.content})

				if problem != "" || s.Result != lang.Red || !maps.Equal(s.Units, edit.units) {
					t.Errorf("got %v %q, units %v; want red, units %v", s.Result, problem, s.Units, edit.units)
				}
				choices := choicesOf(heard)
				if len(choices) == 0 || !reflect.DeepEqual(choices[len(choices)-1], edit.choice) {
					t.Errorf("choices %+v, want the last to be %+v", choices, edit.choice)
				}
			}
		})
	}
}
