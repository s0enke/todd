package langtest

import (
	"testing"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang/toy"
)

// The layout fact's trees hold the steps before the row's, and the after
// tree a bash step's every change (its More), as the catalogue makes them
// (#1648, roborev 2263).
func TestCheckLayoutSteps(t *testing.T) {
	sub := corpus.Change{File: "sub.toy", Write: "sub() {\n\techo 0\n}\n"}
	inSub := corpus.Change{File: "sub.toy", Old: "sub() {\n", New: "sub() {\n\t# zero\n"}
	inAdd := corpus.Change{File: "calc.toy", Old: "add() {\n", New: "add() {\n\t# sum\n"}
	bash := corpus.Change{File: "calc.toy", Old: "add() {\n", New: "# adds\nadd() {\n", More: &inAdd}
	for _, tc := range []struct {
		name   string
		before []corpus.Change
		step   corpus.Change
	}{
		{"a function an earlier step made", []corpus.Change{sub}, inSub},
		{"a bash step's second change", nil, bash},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_EXEC", "")
			changes := tc.before
			for ch := &tc.step; ch != nil; ch = ch.More {
				changes = append(changes, *ch)
			}
			r := Row{Name: "s/step2", Want: "green", Files: map[string]string{"calc.toy": calc, "calc_test.toy": calcTest}, Changes: changes, Before: tc.before, Step: tc.step, Layout: "moved"}

			if err := r.Check(toy.Toy{}, t.TempDir(), nil); err != nil {
				t.Error(err)
			}
		})
	}
}
