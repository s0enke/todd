package cycle

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// Listed names both paths of a tracked rename (roborev 489): git's rename
// detection would name only the new one, and the old file's deletion would
// go unseen (#1222).
func TestRevListedRename(t *testing.T) {
	dir := t.TempDir()
	test := "test_a() {\n\ttrue\n}\n"
	git, revs := vcstest.State{
		Tracked: []string{"c_test.toy"}, Content: map[string]string{"c_test.toy": test},
		Earlier: map[string]string{"a_test.toy": test},
	}.Memory(t, dir)

	names, err := Rev(revs.Earlier).Listed(git, dir)
	slices.Sort(names)

	if err != nil || !slices.Equal(names, []string{"a_test.toy", "c_test.toy"}) {
		t.Errorf("got %v, %v; want [a_test.toy c_test.toy]", names, err)
	}
}
