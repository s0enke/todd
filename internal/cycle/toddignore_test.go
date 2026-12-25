package cycle

import (
	"slices"
	"testing"
)

// Rev.ChangedBy drops the files .toddignore lists, so one it excludes is no
// change even without a record (#1082): the base is then a Rev, and an
// untracked toddignored file would otherwise count as new. git's own
// --exclude-standard follows .gitignore, not .toddignore.
func TestRevChangedDropsToddignored(t *testing.T) {
	root, git := inMemory(t, map[string]string{".toddignore": "notes/x.toy\n", "calc.toy": "x=1\n"},
		map[string]string{"new.toy": "y=1\n", "notes/x.toy": "z=1\n"})

	got := Rev(git.HeadID).ChangedBy(git, root)

	slices.Sort(got)
	if want := []string{"new.toy"}; !slices.Equal(got, want) {
		t.Errorf("Changed = %v, want %v (notes/x.toy is .toddignored)", got, want)
	}
}
