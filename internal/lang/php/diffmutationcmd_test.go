package php

import (
	"reflect"
	"testing"
)

// In diff mode (#492, ADR 0010) Infection mutates only the lines `git diff
// HEAD` adds or changes, in the base repo the cycle builds around the run.
// If it fails or writes no log, as when no test ran a line of the diff
// (Infection then lists not even the uncovered mutants), today's run of the
// whole dir stands in, with no diff flag, into the same report.
func TestDiffMutationFallsBackToTheWholeDir(t *testing.T) {
	p := PHP{Suites: "unit"}

	argv, report := p.DiffMutation("src")

	run := `infection "$@" && [ -f .todd-infection.log ] || infection "$1" "$2" "" --with-uncovered || exit $?`
	want := []string{"sh", "-c", infectionFunc + run + infectionReport, "sh", "src", "unit", "", "--with-uncovered", "--git-diff-lines", "--git-diff-base=HEAD"}
	if _, plainReport := p.Mutation("src", nil); !reflect.DeepEqual(argv, want) || report != plainReport {
		t.Errorf("argv %q, report %q\nwant %q, %q", argv, report, want, plainReport)
	}
}
