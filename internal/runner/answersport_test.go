package runner

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/testrun"
)

// The port for the answers of the detection map as todd wires it: a later check
// of an edit takes what an earlier one kept. A checkpoint has no store (#1834):
// it keeps nothing and takes nothing.
func TestAnswersTakesAStoredAnswerInTheCheckOfAnEdit(t *testing.T) {
	for name, tc := range map[string]struct {
		edit bool
		want []string
	}{
		"the check of an edit": {true, []string{"a"}},
		"a checkpoint":         {false, nil},
	} {
		t.Run(name, func(t *testing.T) {
			root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
			c := ConfigFrom(nil) // no TODD_EXEC: the toy fingerprint runs in the fixture
			c.Cache = t.TempDir()
			check := func() testrun.KeptAnswers {
				if tc.edit {
					c.Outcomes = &OutcomeCache{Lang: toytest.LookedUp{}, Root: root}
				}
				return Answers(git.Adapter{}, c)
			}
			q := testrun.PassTwoQ{Root: root, View: &testrun.View{Without: func(string) bool { return false }}, File: "calc.toy", Mutant: "m"}
			check().KeepPassTwo(q, []string{"a"})

			if got := check().PassTwo(q); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("answer %q; want %q", got, tc.want)
			}
		})
	}
}
