package golang

import (
	"slices"
	"testing"
)

// DiffMutation is Mutation of only the lines git's diff against HEAD
// changes (#361): same tool, config and timeout, no --match.
func TestDiffMutationMutatesChangedLines(t *testing.T) {
	mutation, _ := Go{}.Mutation("calc", nil)
	want := append(slices.Clone(mutation[:len(mutation)-1]), "--git-diff-lines", "--git-diff-base=HEAD", "./calc")

	argv, report := Go{}.DiffMutation("calc")

	if !slices.Equal(argv, want) || report != "report.json" {
		t.Errorf("DiffMutation(calc) = %q, %q; want %q, report.json", argv, report, want)
	}
}
