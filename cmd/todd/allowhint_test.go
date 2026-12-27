package main

import (
	"testing"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// An allow's hint is the tests' result and the step (#1451), then a line
// of its own for each note: the pass-2 mutants (#250), what the check said
// of committed content (#1575) and why a map rerun was wide (#1447), at
// each wide check of a red phase (#1771).
func TestAllowHint(t *testing.T) {
	const wideLine = "\ntodd: this check reran 3239 tests: declarations changed (by_dir: 3227 tests)."
	for _, c := range []struct {
		name string
		v    judge.Verdict
		log  string
		want string
	}{
		{"no note", judge.Verdict{Cause: "red", After: "red"}, "", "todd allow · tests now: RED (red phase: a test fails after this test edit)"},
		{"pass 2, then a wide rerun", judge.Verdict{Cause: "red", After: "red"}, pass2("a/a.go", 3, "a", "", "", 1000) + mapLine,
			"todd allow · tests now: RED (red phase: a test fails after this test edit)\n" +
				"todd: 1 mutant(s) needed pass 2 (1s): their own package's tests miss them.\n" +
				"  a/a.go:3 branch/if: no test catches it (1s)\n" +
				"A unit test in the mutant's own package would catch it in pass 1, in seconds." + wideLine},
		{"committed content", judge.Verdict{Cause: "committed-content", Reason: "the check said test-passes: x; the last green did not move"}, "",
			"todd allow · tests now: NOT JUDGED (committed-content)\n" +
				"todd: the check said test-passes: x; the last green did not move"},
	} {
		t.Run(c.name, func(t *testing.T) {
			for range 2 { // the second hint says all the first said (#1771)
				if got := allowHint(lang.Test, c.v, []byte(c.log)); got != c.want {
					t.Errorf("got\n%s\nwant\n%s", got, c.want)
				}
			}
		})
	}
}
