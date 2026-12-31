package runner

import (
	"testing"

	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// An attempt runs once and keeps its problem; without one, each call runs.
func TestAttemptRunsOnce(t *testing.T) {
	for name, tc := range map[string]struct {
		a    *Attempt
		runs int
	}{"an attempt": {&Attempt{}, 1}, "none": {nil, 2}} {
		t.Run(name, func(t *testing.T) {
			runs := 0
			run := func() string { runs++; return "a problem" }

			first, second := tc.a.Do(run), tc.a.Do(run)

			if runs != tc.runs || first != "a problem" || second != "a problem" {
				t.Errorf("got %d runs, %q and %q; want %d and the problem twice", runs, first, second, tc.runs)
			}
		})
	}
}

// Each edit check has its own attempt at the last green's map (#1422).
func TestForEditTriesTheLastGreensMapPerCheck(t *testing.T) {
	one := ForEdit(vcstest.Memory{NoRepo: true}, Config{}, toy.Toy{}, "proj")
	two := ForEdit(vcstest.Memory{NoRepo: true}, one, toy.Toy{}, "proj")

	if one.LastGreenMap == nil || two.LastGreenMap == nil || one.LastGreenMap == two.LastGreenMap {
		t.Errorf("attempts %p and %p, want two of their own", one.LastGreenMap, two.LastGreenMap)
	}
}
