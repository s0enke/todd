package php

import (
	"reflect"
	"testing"
)

// In diff mode (#492, ADR 0010) Infection mutates only the lines `git diff
// HEAD` adds or changes, in the base repo the cycle builds around the run:
// Mutation's run with --git-diff-lines and the base, into the same report.
func TestDiffMutationIsMutationOnTheDiff(t *testing.T) {
	p := PHP{Suites: "unit"}

	argv, report := p.DiffMutation("src")

	plain, plainReport := p.Mutation("src", nil)
	if want := append(plain, "--git-diff-lines", "--git-diff-base=HEAD"); !reflect.DeepEqual(argv, want) || report != plainReport {
		t.Errorf("argv %q, report %q\nwant %q, %q", argv, report, want, plainReport)
	}
}
