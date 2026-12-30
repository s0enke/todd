package main

import (
	"strings"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// stubNext is the next step after a test edit that leaves code that does not
// build: the full code now would skip red (amber-passes).
const stubNext = "\nnext: if the build misses new production code, add only a stub that builds, so that a test fails on an assertion. Then write the real code." +
	"\nA production edit from amber straight to green is denied, unless the test files are those of the last green."

// prodNext is the same after a production edit, which can also be half of a
// refactor (Q107): there a stub would break passing tests.
const prodNext = "\nnext: if a new test waits for this code, add only a stub that builds, so that the test fails on an assertion. Then write the real code." +
	"\nIf this is a refactor and no test file changed, finish the change: a stub would break passing tests." +
	"\nA production edit from amber straight to green is denied, unless the test files are those of the last green."

// stepHint is the head of the hint of an allow v of an edit to a file of
// this kind (#1451): the tests' result after the edit first, in capitals,
// then the step in words, and the next step where one is known.
func stepHint(kind lang.Kind, v judge.Verdict) string {
	result, why, _ := strings.Cut(v.After, "/")
	now, step, next := strings.ToUpper(result), v.Cause, ""
	switch {
	case v.Cause == "committed-content": // the check denied: allowHint adds its reason below
		now = "NOT JUDGED"
	case result == "":
		now = "NOT RUN"
	case v.Cause == "removal":
		next = "\n" + v.Reason // names the tests to delete (#1000)
	case why == "compile-error" && kind == lang.Test:
		step, next = "the code does not build", stubNext
	case why == "compile-error":
		step, next = "the code does not build", prodNext
	case why != "":
		step = why
	case result == lang.Red.String() && kind == lang.Test: // a new or changed test, or one a removal left
		step = "red phase: a test fails after this test edit"
	case result == lang.Red.String():
		step = "red phase: a test still fails; make it pass next"
		if v.Cause == "amber" { // amber before does not say that a test failed on an assertion
			step = "red phase: a test fails; make it pass next"
		}
	case v.Cause == "red":
		step = "the failing test passes: cycle closed"
		if kind == lang.Test {
			step = "the tests pass again: cycle closed"
		}
		if v.Reason != "" { // mutants off, also for a testing helper (#2261)
			step += "; " + v.Reason
		}
	case v.Cause == "refactor" && v.Reason != "": // mutants off, also for a testing helper (#2261)
		step = v.Reason
	case v.Cause == "refactor" && kind == lang.Test: // from green, from red with the tests taken back, or the end of a removal
		step = "no detection was lost"
	}
	return "todd allow · tests now: " + now + " (" + step + ")" + next
}
