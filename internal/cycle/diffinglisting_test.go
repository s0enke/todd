package cycle

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// listTool is a diffTool that also lists the mutants of only the changed
// lines (#1102); it echoes dir so a run that drops it shows.
type listTool struct {
	diffTool
	list []string
}

func (t listTool) DiffMutantList(dir string) ([]string, string) {
	return append(slices.Clone(t.list), dir), "list.json"
}

// The pass-one helper lists only the diff's mutants through the diff-mode
// listing argv, in the base repo the diff run uses (#1102), so it runs exactly
// the set the diff run mutates. crossDiffing lists it too, through diffing.
func TestDiffingListsTheDiffInTheBaseRepo(t *testing.T) {
	tool := listTool{list: []string{"mutago", "--git-diff-lines"}}
	want := runner.BaseRepo([]string{"mutago", "--git-diff-lines", "calc"})
	for _, tc := range []struct {
		name string
		l    lang.Language
	}{
		{"diffing", diffing{d: tool}},
		{"crossDiffing", crossDiffing{diffing: diffing{d: tool}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lm, ok := tc.l.(interface {
				Listing() lang.Language
			})
			if !ok {
				t.Fatalf("%T does not list the diff", tc.l)
			}
			argv, report := lm.Listing().Mutation("calc", nil)
			if !slices.Equal(argv, want) || report != "list.json" {
				t.Errorf("got %v %q, want %v list.json", argv, report, want)
			}
		})
	}
}
