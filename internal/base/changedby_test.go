package base

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
)

// listsNew is a VCS port whose .toddignore answer is new.toy; git answers
// its other questions.
type listsNew struct{ git.Adapter }

func (listsNew) IgnoredBy(string, string) map[string]bool { return map[string]bool{"new.toy": true} }

// Record.ChangedBy asks the port it is given which files .toddignore lists
// (#1666).
func TestRecordChangedByAsksThePort(t *testing.T) {
	inRecord := map[string]string{"calc.toy": add}
	root := fixture.Committed(t, map[string]string{"calc.toy": add, "new.toy": mul, "other.toy": sub})
	r, _ := Next(toy.Toy{}, Record{}, inRecord, Step{Allowed: true, Green: true, Judged: true})

	got := r.ChangedBy(listsNew{}, root)

	slices.Sort(got)
	if want := []string{"other.toy"}; !slices.Equal(got, want) {
		t.Errorf("ChangedBy = %v, want %v (the port lists new.toy)", got, want)
	}
}
