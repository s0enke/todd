package refactor

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// declared is toy whose listing lists the mutant of its top-level LIMIT
// line, or fails (no report), and whose standing answer puts that line on
// add's body, which uses it; with failsAfter, every answer after the first
// fails. It records the tests each units run names.
type declared struct {
	toy.Toy
	listFails, failsAfter bool
	answered              *int
	named                 *[]string
}

func (d declared) MutantList(string, []string) ([]string, string) {
	if d.listFails {
		return []string{"true"}, "report"
	}
	return []string{"sh", "-c", `printf 'killed calc.toy 1 LIMIT=10\n' > report`}, "report"
}

func (declared) StandingCommand([]lang.Line) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"true"}}
}

func (d declared) ParseStanding([]byte) (map[lang.Line]lang.Stand, error) {
	*d.answered++
	if d.failsAfter && *d.answered > 1 {
		return nil, errors.New("not the answer")
	}
	return map[lang.Line]lang.Stand{{File: "calc.toy", Line: 1}: {Lines: []lang.Line{{File: "calc.toy", Line: 4}}}}, nil
}

func (d declared) UnitsCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	for _, u := range units {
		*d.named = append(*d.named, u.Test)
	}
	return d.Toy.UnitsCommand(limit, units)
}

// A green test edit is judged on the declarations its tests reach too
// (#855): loosening the check that caught LIMIT's mutant is weakened, so
// is moving the test off every line that uses it, though another test
// reads LIMIT; an edit that keeps the check, or one whose test never
// caught it, is a refactor. Only the edited test runs for it. A listing
// or a standing answer that fails is todd's problem.
func TestRefactorJudgesDeclarations(t *testing.T) {
	for _, row := range []struct {
		name, base, check     string
		listFails, failsAfter bool
		verdict, cause        string
	}{
		{name: "loosened", check: `[ -n "$(add 2 3)" ]`, verdict: "deny", cause: "test-weakened"},
		{name: "off its uses", check: `[ "$(sub 3 2)" = 1 ]`, verdict: "deny", cause: "test-weakened"},
		{name: "kept", check: `[ "$(add 3 2)" = 5 ]`, verdict: "allow", cause: "refactor"},
		{name: "never caught", base: `[ -n "$(add 3 2)" ]`, check: `[ -n "$(add 2 3)" ]`, verdict: "allow", cause: "refactor"},
		{name: "the listing fails", check: `[ -n "$(add 2 3)" ]`, listFails: true, verdict: "deny", cause: "todd-error"},
		{name: "the answer after fails", check: `[ -n "$(add 2 3)" ]`, failsAfter: true, verdict: "deny", cause: "todd-error"},
	} {
		t.Run(row.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			test := func(check string) string {
				return ". ./calc.toy\ntest_add() {\n\t" + check + "\n}\n\ntest_limit() {\n\t[ \"$LIMIT\" = 10 ]\n}\n"
			}
			base := row.base
			if base == "" {
				base = `[ "$(add 2 3)" = 5 ]`
			}
			root := fixture.Committed(t, map[string]string{
				"calc.toy":      "LIMIT=10\n\nadd() {\n\techo $(($1 + $2 + LIMIT - 10))\n}\n\nsub() {\n\techo $(($1 - $2))\n}\n",
				"calc_test.toy": test(base),
			})
			c := runner.LoadConfig()
			c.TestTimeout = 10 * time.Second
			c.Base = "HEAD"
			answered := 0
			var named []string

			got := OfGated(runwire.Broker, runwire.Kept, git.Adapter{}, declared{listFails: row.listFails, failsAfter: row.failsAfter, answered: &answered, named: &named}, c, root, "calc_test.toy", test(row.check), judge.State{Result: lang.Green}, nil)

			if got.Verdict != row.verdict || got.Cause != row.cause || row.cause == "test-weakened" && !strings.Contains(got.Reason, "calc.toy:1") {
				t.Errorf("got %s %q (%s), want %s %q", got.Verdict, got.Cause, got.Reason, row.verdict, row.cause)
			}
			for _, name := range named {
				if name != "test_add" {
					t.Errorf("a units run named %q, want only the edited test_add: %q", name, named)
					break
				}
			}
		})
	}
}
