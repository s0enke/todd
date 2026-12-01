package golang

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

var _ lang.FuncsDiffMutator = Go{}

// Diff mode narrowed to funcs mutates only the changed lines in those
// functions (#754): a shard of a package's changed functions. nil, the
// whole package (a change outside any function), stays diff mode alone.
func TestDiffMutationOfFuncs(t *testing.T) {
	diff, _ := Go{}.DiffMutation("calc")
	testsDiff, _ := Go{}.TestsDiffMutation("calc", []string{"TestAdd"}, 30*time.Second)
	match := func(argv []string) []string {
		return append(slices.Clone(argv[:len(argv)-1]), "--match=^(Add|Sub)$", "./calc")
	}
	of, report := Go{}.DiffMutationOf("calc", []string{"Add", "Sub"})
	testsOf, testsReport := Go{}.TestsDiffMutationOf("calc", []string{"Add", "Sub"}, []string{"TestAdd"}, 30*time.Second)
	whole, _ := Go{}.DiffMutationOf("calc", nil)
	testsWhole, _ := Go{}.TestsDiffMutationOf("calc", nil, []string{"TestAdd"}, 30*time.Second)

	for _, c := range []struct {
		name      string
		got, want []string
	}{
		{"funcs", of, match(diff)},
		{"tests of funcs", testsOf, match(testsDiff)},
		{"whole package", whole, diff},
		{"tests of the whole package", testsWhole, testsDiff},
	} {
		if !slices.Equal(c.got, c.want) {
			t.Errorf("%s: argv %q, want %q", c.name, c.got, c.want)
		}
	}
	if report != "report.json" || testsReport != "report.json" {
		t.Errorf("reports %q, %q; want report.json", report, testsReport)
	}
}
