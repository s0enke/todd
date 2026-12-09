package golang

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// After the preamble, Planned writes the limit core gives it (#1136): a
// shard's 0 and a rerun's alone become that limit in seconds, with
// --todd-checked; core keeps Q84's rule.
func TestPlannedGivenLimit(t *testing.T) {
	timed, _ := Go{}.Mutation("calc", []string{"Add"})
	for _, c := range []struct {
		name string
		run  lang.MutationRun
		want []string
	}{
		{"a shard", lang.MutationRun{Limit: 40 * time.Second}, []string{"sh", "-c", mutagoRun, "sh", "--todd-limit=40", "--todd-run=", "--todd-checked", "--match=^(Add)$", "./calc"}},
		{"a rerun", lang.MutationRun{Mutant: "m1", Limit: 40 * time.Second}, []string{"sh", "-c", mutagoRun, "sh", "--todd-limit=40", "--todd-run=", "--todd-checked", "--match=^(Add)$", "--run-mutant-id=m1", "./calc"}},
	} {
		if got := (Go{}).Planned(timed, c.run); !slices.Equal(got, c.want) {
			t.Errorf("%s: Planned = %q, want %q", c.name, got, c.want)
		}
	}
}
