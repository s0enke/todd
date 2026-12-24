package mutation

import (
	"maps"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// Core applies each pass-one mutant's diff and sends the mutated file in the
// run, by mutant ID (#1137): the adapter only writes it.
func TestCaughtInSendsMutatedFiles(t *testing.T) {
	root := caughtInRoot(t)
	c := runner.LoadConfig()
	c.PassOne = true
	l := newCaughtPassOne("printf 'k m1\\n' > report")

	_, problem := caughtWithCPU(git.Adapter{}, l, c, map[string]string{".": "."}, root, nil, []lang.Mutant{caughtInMutant("m1")}, func(lang.Mutant) []lang.Unit {
		return []lang.Unit{{Package: ".", Test: "test_weak"}}
	})

	if want := map[string]string{"m1": "add() {\n:\n}\n"}; problem != "" || len(*l.runs) != 1 || !maps.Equal((*l.runs)[0].Mutated, want) {
		t.Errorf("problem %q, runs %+v; want one run with mutated %v", problem, *l.runs, want)
	}
}

// A mutant whose diff does not apply is a problem core reports (#1137), as in
// pass two, even when the helper's report names it killed.
func TestCaughtInReportsAnUnappliableDiff(t *testing.T) {
	root := caughtInRoot(t)
	c := runner.LoadConfig()
	c.PassOne = true
	l := newCaughtPassOne("printf 'k m1\\n' > report")
	m := caughtInMutant("m1")
	m.Diff = "@@ -2 +2 @@\n-\tno such line\n+:\n"

	_, problem := caughtWithCPU(git.Adapter{}, l, c, map[string]string{".": "."}, root, nil, []lang.Mutant{m}, func(lang.Mutant) []lang.Unit {
		return []lang.Unit{{Package: ".", Test: "test_weak"}}
	})

	if !strings.HasPrefix(problem, "todd could not apply the mutant calc.toy:2 statement/remove") {
		t.Errorf("problem %q; want the diff that does not apply", problem)
	}
}
