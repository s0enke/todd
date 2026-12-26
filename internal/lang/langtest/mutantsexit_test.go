package langtest

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/corpus"
)

// failingToy is diffToy whose run prints its report and then fails.
type failingToy struct{ diffToy }

func (d failingToy) DiffMutation(string) ([]string, string) {
	return []string{"sh", "-c", `printf '%s' "$1"; exit 3`, "sh", d.report}, ""
}

// The report of a mutation run that failed is not read, as todd does not
// (Q148): the row fails and names the exit code (#1810).
func TestCheckMutantsNeedsExitZero(t *testing.T) {
	t.Setenv("TODD_EXEC", "")
	sub := "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	step := corpus.Change{File: "calc.toy", Old: "$1 - $2", New: "$2 - $1"}
	r := Row{Name: "s/step1", Want: "green", Files: map[string]string{"calc.toy": sub, "calc_test.toy": calcTest}, Step: step, Changes: []corpus.Change{step}, Mutants: "survived"}

	err := r.Check(failingToy{diffToy{report: "survived calc.toy 5 \techo $(($2 - $1))\n"}}, t.TempDir(), nil)

	if err == nil || !strings.Contains(err.Error(), "exit 3") {
		t.Errorf("got %v, want a failed run with exit 3", err)
	}
}
