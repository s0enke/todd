package covcache

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
)

// A line in a file a copy may run unseen (Q105, #920) is covered by its
// own units and by those of the lines standing for it.
func TestCoveringTestsUnseenOwnAndStanding(t *testing.T) {
	own := lang.Unit{Package: "p", Test: "TestOwn", Ran: []lang.Block{{File: "page.html", From: 2, To: 2}}}
	use := lang.Unit{Package: "p", Test: "TestUse", Ran: []lang.Block{{File: "p.go", From: 10, To: 10}}}
	cov := lang.CoverageMap{Units: []lang.Unit{own, use}, Unseen: []string{"page.html"}}
	line := lang.Line{File: "page.html", Line: 2}
	standing := func([]lang.Line) (map[lang.Line]lang.Stand, error) {
		return map[lang.Line]lang.Stand{line: {Lines: []lang.Line{{File: "p.go", Line: 10}}}}, nil
	}

	covering, _, err := covermap.CoveringTests(cov, []lang.Line{line}, standing)

	tests := func(us []lang.Unit) []string {
		var names []string
		for _, u := range us {
			names = append(names, u.Test)
		}
		return names
	}
	if got := tests(covering[line]); err != nil || len(got) != 2 || !slices.Contains(got, "TestOwn") || !slices.Contains(got, "TestUse") {
		t.Errorf("covering %v, err %v; want TestOwn and TestUse", got, err)
	}
}
