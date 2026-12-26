package mutation

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// countingParts is a listedPassOne that keeps in how many parts its listing
// is split.
type countingParts struct {
	listedPassOne
	parts *[]int
}

func (p countingParts) Parts(listing []byte, n int) ([]map[string]string, error) {
	*p.parts = append(*p.parts, n)
	return p.listedPassOne.Parts(listing, n)
}

// The helper is one run of the whole package (#1099), so its listing is one
// part.
func TestSetByHelperListingIsOnePart(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	var got lang.PassOneRun
	var parts []int
	l := countingParts{newListedPassOne(t, "", &got), &parts}
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}

	_, problem := setByAnswering(l, plainSelection(l, c, root), c, parseStatus("e"), root, ".", nil, []string{"A"})

	if problem != "" || got.Limit == 0 || !slices.Equal(parts, []int{1}) {
		t.Errorf("problem %q, helper run %+v, parts %v; want a run at a limit, of one part", problem, got, parts)
	}
}
