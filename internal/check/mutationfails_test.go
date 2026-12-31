package check

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A production edit from red to green whose mutation run fails is denied
// as a todd error, never judged without its mutants: here the run cannot
// finish within TODD_MUTATION_TIMEOUT.
func TestProdEditMutationRunFails(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("TODD_MUTATION_TIMEOUT", "1ms")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo 0\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})

	got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, "calc.toy", "add() {\n\techo $(($1 + $2))\n}\n")

	if got.Verdict != "deny" || got.Cause != "todd-error" || !strings.Contains(got.Reason, "TODD_MUTATION_TIMEOUT") {
		t.Errorf("got %+v, want deny todd-error naming TODD_MUTATION_TIMEOUT", got)
	}
}
