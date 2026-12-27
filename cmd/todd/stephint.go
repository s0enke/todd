package main

import (
	"strings"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// stubNext is the next step after an edit that leaves code that does not
// build: the full code now would skip red (amber-passes).
const stubNext = "\nnext: add only a stub that builds, so that a test fails on an assertion. Then write the real code." +
	"\nAn edit from amber straight to green is denied, unless the test files are those of the last green."

// stepHint is the head of the hint of an allow v of an edit to a file of
// this kind (#1451): the tests' result after the edit first, in capitals,
// then the step in words.
func stepHint(kind lang.Kind, v judge.Verdict) string {
	result, why, _ := strings.Cut(v.After, "/")
	now, step, next := strings.ToUpper(result), v.Cause, ""
	switch {
	case v.Cause == "committed-content": // the check denied: its reason is on the hint's next line
		now = "NOT JUDGED"
	case result == "":
		now = "NOT RUN"
	case v.Cause == "removal":
		step = "removal: delete the tests of the removed code next"
	case why == "compile-error":
		step, next = "the code does not build", stubNext
	case why != "":
		step = why + ": no test failed on an assertion"
	case result == lang.Red.String() && kind == lang.Test:
		step = "a new or changed test fails; make it pass next"
	case result == lang.Red.String():
		step = "red phase: a test still fails; make it pass next"
	case v.Cause == "red" && kind == lang.Test:
		step = "the tests pass again: cycle closed"
	case v.Cause == "red":
		step = "the failing test passes: cycle closed"
	case v.Cause == "refactor" && kind == lang.Test: // from green, or from red with the tests taken back
		step = "the tests still detect what they did"
	}
	return "todd allow · tests now: " + now + " (" + step + ")" + next
}
