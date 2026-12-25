package cycle

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// listsNew is a VCS port whose .toddignore answer is new.toy; the in-memory
// adapter answers its other questions.
type listsNew struct{ vcstest.Memory }

func (listsNew) IgnoredBy(string, string) map[string]bool { return map[string]bool{"new.toy": true} }

// Rev.ChangedBy asks the port it is given which files .toddignore lists
// (#1666).
func TestRevChangedByAsksThePort(t *testing.T) {
	root, git := inMemory(t, map[string]string{"calc.toy": "x=1\n"}, map[string]string{"new.toy": "y=1\n", "other.toy": "y=1\n"})

	got := Rev(git.HeadID).ChangedBy(listsNew{git}, root)

	slices.Sort(got)
	if want := []string{"other.toy"}; !slices.Equal(got, want) {
		t.Errorf("ChangedBy = %v, want %v (the port lists new.toy)", got, want)
	}
}
