package check

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// standingToy is toy with a canned standing answer (lang.Standing): its
// command, argv, runs, and the answer is answer.
type standingToy struct {
	toy.Toy
	argv   []string
	answer map[lang.Line]lang.Stand
}

func (k standingToy) StandingCommand([]lang.Line) *lang.Analysis {
	return &lang.Analysis{Argv: k.argv}
}

func (k standingToy) ParseStanding([]byte) (map[lang.Line]lang.Stand, error) {
	return k.answer, nil
}

// A changed declaration whose uses no test runs is denied before any
// mutation (Q102, #853), through the adapter's standing answer; an answer
// that cannot be had is a todd-error. Without the answer, as before.
func TestUnrunChangedDeclarationDenied(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	head := map[string]string{"calc.toy": "check() {\n\treturn 0\n}\n", "calc_test.toy": ". ./calc.toy\ntest_check() {\n\tcheck 1\n}\n"}
	edit := "check() {\n\treturn 0\n}\nlimit=10\n"
	untested := map[lang.Line]lang.Stand{{File: "calc.toy", Line: 4}: {Lines: []lang.Line{{File: "calc.toy", Line: 9}}}}
	for _, c := range []struct {
		name           string
		l              lang.Language
		verdict, cause string
		reason         string // "": the tool's own words
	}{
		{"uses no test runs", standingToy{argv: []string{"true"}, answer: untested}, "deny", "untested-change", "no test runs calc.toy:4: first write a test that runs the change"},
		{"no answer", standingToy{argv: []string{"todd-no-such-command"}}, "deny", "todd-error", ""},
		{"a language without the answer", toy.Toy{}, "allow", "refactor", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, head)
			makeStart(t, git.Adapter{}, c.l, root)

			got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, c.l, runner.LoadConfig(), root, "calc.toy", edit)

			if string(got.Verdict) != c.verdict || got.Cause != c.cause || c.reason != "" && got.Reason != c.reason {
				t.Errorf("got %+v, want %s %s %q", got, c.verdict, c.cause, c.reason)
			}
		})
	}
}
