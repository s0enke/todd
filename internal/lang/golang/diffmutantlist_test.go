package golang

import (
	"slices"
	"testing"
)

// DiffMutantList lists the mutants DiffMutation would run — the changed
// lines only (#361) — without running tests: --exec=true as MutantList, in
// diff mode, so the pass-one helper runs exactly mutago's restricted set
// (#1102).
func TestDiffMutantListListsChangedLines(t *testing.T) {
	list, _ := Go{}.MutantList("calc", nil)
	tool := list[:4] // sh -c <mutagoRun> sh
	want := append(slices.Clone(tool), "--exec=true", "--git-diff-lines", "--git-diff-base=HEAD", "./calc")

	argv, report := Go{}.DiffMutantList("calc")

	if !slices.Equal(argv, want) || report != "report.json" {
		t.Errorf("DiffMutantList(calc) = %q, %q; want %q, report.json", argv, report, want)
	}
}
