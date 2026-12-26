package langtest

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/corpus"
)

// stdoutToy is diffToy whose run names no report file: it prints the report
// (Q149) and logs on stderr.
type stdoutToy struct{ diffToy }

func (d stdoutToy) DiffMutation(string) ([]string, string) {
	return []string{"sh", "-c", `echo log >&2; printf '%s' "$1"`, "sh", d.report}, ""
}

// The mutants fact of an adapter whose run answers on stdout is read there
// (#1810).
func TestCheckMutantsOnStdout(t *testing.T) {
	t.Setenv("TODD_EXEC", "")
	sub := "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	step := corpus.Change{File: "calc.toy", Old: "$1 - $2", New: "$2 - $1"}
	r := Row{Name: "s/step1", Want: "green", Files: map[string]string{"calc.toy": sub, "calc_test.toy": calcTest}, Step: step, Changes: []corpus.Change{step}, Mutants: "survived"}

	survived := r.Check(stdoutToy{diffToy{report: "survived calc.toy 5 \techo $(($2 - $1))\n"}}, t.TempDir(), nil)
	detected := r.Check(stdoutToy{diffToy{report: "killed calc.toy 2 \techo $(($1 + $2))\n"}}, t.TempDir(), nil)

	if survived != nil || detected == nil || !strings.Contains(detected.Error(), "calc.toy:2 detected") {
		t.Errorf("a survivor: %v, want none; only a detected mutant: %v, want it named", survived, detected)
	}
}
