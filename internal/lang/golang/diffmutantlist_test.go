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

// Diff listing narrowed to funcs lists only the changed lines in those
// functions (#754, #1102): --match before the package dir, as DiffMutationOf
// narrows the run, so the pass-one helper of a funcs target lists the same set
// the funcs run mutates. nil funcs lists the whole diff.
func TestDiffMutantListOfFuncs(t *testing.T) {
	of, ok := any(Go{}).(interface {
		DiffMutantListOf(dir string, funcs []string) ([]string, string)
	})
	if !ok {
		t.Fatal("Go does not narrow its diff listing to funcs")
	}
	list, _ := Go{}.DiffMutantList("calc")
	match := append(slices.Clone(list[:len(list)-1]), "--match=^(Add|Sub)$", list[len(list)-1])

	got, report := of.DiffMutantListOf("calc", []string{"Add", "Sub"})
	whole, _ := of.DiffMutantListOf("calc", nil)

	if !slices.Equal(got, match) || report != "report.json" {
		t.Errorf("DiffMutantListOf(calc, funcs) = %q, %q; want %q, report.json", got, report, match)
	}
	if !slices.Equal(whole, list) {
		t.Errorf("DiffMutantListOf(calc, nil) = %q; want the whole diff %q", whole, list)
	}
}
