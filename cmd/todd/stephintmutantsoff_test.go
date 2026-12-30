package main

import (
	"testing"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// With mutants off the hint of a green test edit says what todd did not
// check (#2261), in place of "no detection was lost" and beside the end of
// a cycle.
func TestStepHintMutantsOff(t *testing.T) {
	green := judge.State{Result: lang.Green}
	for _, c := range []struct {
		name string
		v    judge.Verdict
		want string
	}{
		{"a changed test", judge.Allowed("refactor", green).Unmutated(false), "todd allow · tests now: GREEN (mutants off: not checked if this edit weakens a test)"},
		{"an added test", judge.Allowed("refactor", green).Unmutated(true), "todd allow · tests now: GREEN (mutants off: not checked if the new test detects anything new)"},
		{"the end of a cycle", judge.Allowed("red", green).Unmutated(false), "todd allow · tests now: GREEN (the tests pass again: cycle closed; mutants off: not checked if this edit weakens a test)"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := stepHint(lang.Test, c.v); got != c.want {
				t.Errorf("got\n%s\nwant\n%s", got, c.want)
			}
		})
	}
}
