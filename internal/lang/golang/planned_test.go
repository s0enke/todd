package golang

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// Planned plans a run's argv in one place (#400): a rerun's
// --run-mutant-id; after the preamble, the limit core gives
// (TestPlannedGivenLimit). mutation composes none of them. Asserted through
// Planned's output only.
func TestPlanned(t *testing.T) {
	timed, _ := Go{}.Mutation("calc", []string{"Add"})
	for _, c := range []struct {
		name string
		run  lang.MutationRun
		want []string
	}{
		{"a rerun", lang.MutationRun{Mutant: "m1"}, []string{"sh", "-c", mutagoRun, "sh", "--todd-limit=alone", "--todd-run=", "--match=^(Add)$", "--run-mutant-id=m1", "./calc"}},
		{"a shard", lang.MutationRun{}, timed},
	} {
		if got := (Go{}).Planned(timed, c.run); !slices.Equal(got, c.want) {
			t.Errorf("%s: Planned = %q, want %q", c.name, got, c.want)
		}
	}
}
