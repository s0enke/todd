package langtest

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/corpus"
)

// hangingToy is diffToy whose run writes its report file and then hangs.
type hangingToy struct{ diffToy }

func (d hangingToy) DiffMutation(string) ([]string, string) {
	return []string{"sh", "-c", `printf '%s' "$1" > mutants.txt; exec sleep 60`, "sh", d.report}, "mutants.txt"
}

// The report file of a mutation run that timed out is not read (#1810).
func TestCheckMutantsNeedsAnEndedRun(t *testing.T) {
	t.Setenv("TODD_EXEC", "")
	t.Setenv("TODD_MUTATION_TIMEOUT", "-9s") // with the runner's grace of 10 s: 1 s
	sub := "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	step := corpus.Change{File: "calc.toy", Old: "$1 - $2", New: "$2 - $1"}
	r := Row{Name: "s/step1", Want: "green", Files: map[string]string{"calc.toy": sub, "calc_test.toy": calcTest}, Step: step, Changes: []corpus.Change{step}, Mutants: "survived"}

	err := r.Check(hangingToy{diffToy{report: "survived calc.toy 5 \techo $(($2 - $1))\n"}}, t.TempDir(), nil)

	if err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Errorf("got %v, want a run that timed out", err)
	}
}
