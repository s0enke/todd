package main

import (
	"testing"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/mutants/mode"
)

// A testing helper is a production file by its name, and an edit to it is
// judged as a test edit (Q104): its hint has the reason too.
func TestStepHintMutantsOffOfATestingHelper(t *testing.T) {
	green := judge.State{Result: lang.Green}
	for _, c := range []struct {
		name string
		v    judge.Verdict
		want string
	}{
		{"from green", judge.Allowed("refactor", green).Unasked(mode.Off, []mode.Question{mode.Lost}), "todd allow · tests now: GREEN (mutants off: not checked if this edit weakens a test)"},
		{"the end of a cycle", judge.Allowed("red", green).Unasked(mode.Off, []mode.Question{mode.Lost}), "todd allow · tests now: GREEN (the failing test passes: cycle closed; mutants off: not checked if this edit weakens a test)"},
		{"mutants on, an added test", judge.AddedTests([]lang.Mutant{{}}), "todd allow · tests now: GREEN (test-added)"},
		{"the end of a cycle, no reason", judge.Allowed("red", green), "todd allow · tests now: GREEN (the failing test passes: cycle closed)"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := stepHint(lang.Production, c.v); got != c.want {
				t.Errorf("got\n%s\nwant\n%s", got, c.want)
			}
		})
	}
}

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
		{"a changed test", judge.Allowed("refactor", green).Unasked(mode.Off, []mode.Question{mode.Lost}), "todd allow · tests now: GREEN (mutants off: not checked if this edit weakens a test)"},
		{"an added test", judge.Allowed("refactor", green).Unasked(mode.Off, []mode.Question{mode.New}), "todd allow · tests now: GREEN (mutants off: not checked if the new test detects anything new)"},
		{"the end of a cycle", judge.Allowed("red", green).Unasked(mode.Off, []mode.Question{mode.Lost}), "todd allow · tests now: GREEN (the tests pass again: cycle closed; mutants off: not checked if this edit weakens a test)"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := stepHint(lang.Test, c.v); got != c.want {
				t.Errorf("got\n%s\nwant\n%s", got, c.want)
			}
		})
	}
}
