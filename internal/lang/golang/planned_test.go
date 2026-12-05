package golang

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// Planned plans a run's argv in one place (#400): a rerun's
// --run-mutant-id, and after the preamble the limit (Q84's rule of the
// timed run, 7.3 s -> 25 s) and --todd-checked. mutation composes none of
// them. #754 made the order of Rerun and prepared irrelevant (both limits
// are now the one rule). Asserted through Planned's output only.
func TestPlanned(t *testing.T) {
	timed, _ := Go{}.Mutation("calc", []string{"Add"})
	pre := []byte(`{"test_ns": 7300000000, "ns": 2500000000}`)
	for _, c := range []struct {
		name string
		run  lang.MutationRun
		want []string
	}{
		{"rerun after the preamble", lang.MutationRun{Mutant: "m1", Prepared: pre}, []string{"sh", "-c", mutagoRun, "sh", "--todd-limit=25", "--todd-run=", "--todd-checked", "--match=^(Add)$", "--run-mutant-id=m1", "./calc"}},
		{"a shard after the preamble", lang.MutationRun{Prepared: pre}, []string{"sh", "-c", mutagoRun, "sh", "--todd-limit=25", "--todd-run=", "--todd-checked", "--match=^(Add)$", "./calc"}},
		{"a rerun", lang.MutationRun{Mutant: "m1"}, []string{"sh", "-c", mutagoRun, "sh", "--todd-limit=alone", "--todd-run=", "--match=^(Add)$", "--run-mutant-id=m1", "./calc"}},
		{"a shard", lang.MutationRun{}, timed},
	} {
		if got := (Go{}).Planned(timed, c.run); !slices.Equal(got, c.want) {
			t.Errorf("%s: Planned = %q, want %q", c.name, got, c.want)
		}
	}
}
