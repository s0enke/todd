package refactor

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
)

// A test edit in a package without production code is judged on the
// declarations its tests reach too (#855): loosening the e2e check that
// caught LIMIT's mutant in calc is weakened. Toy runs each test from the
// root.
func TestTestOnlyRefactorJudgesDeclarations(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	e2e := func(check string) string { return ". ./calc.toy\ntest_add() {\n\t" + check + "\n}\n" }
	root := fixture.Committed(t, map[string]string{
		"calc.toy":         "LIMIT=10\n\nadd() {\n\techo $(($1 + $2 + LIMIT - 10))\n}\n",
		"e2e/add_test.toy": e2e(`[ "$(add 2 3)" = 5 ]`),
	})
	answered := 0
	var named []string

	got := OfGated(runwire.Broker, runwire.Kept, git.Adapter{}, declared{answered: &answered, named: &named}, headConfig(), root, "e2e/add_test.toy", e2e(`[ -n "$(add 2 3)" ]`), judge.State{Result: lang.Green}, nil)

	if got.Verdict != "deny" || got.Cause != "test-weakened" || !strings.Contains(got.Reason, "calc.toy:1") {
		t.Errorf("got %s %q (%s), want deny test-weakened on calc.toy:1", got.Verdict, got.Cause, got.Reason)
	}
}
