package toddignore

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
)

// asked is a VCS port that records each IgnoredBy question it is asked;
// git answers its other questions.
type asked struct {
	git.Adapter
	calls *[]string
}

func (a asked) IgnoredBy(root, patterns string) map[string]bool {
	*a.calls = append(*a.calls, root+"|"+patterns)
	return nil
}

// Listed asks the port once with .toddignore's whole text, and Lists once
// with its content in place of .toddignore's (#1085): the port reads the
// patterns together, so a later !dir/keep re-includes keep.
func TestListedAndListsAskOnceWithTheWholeText(t *testing.T) {
	root := t.TempDir()
	fixture.WriteFile(t, filepath.Join(root, ".toddignore"), "gen/*\n!gen/keep.go\n\nmain.go\n")

	var listed []string
	Listed(asked{calls: &listed}, root)
	var lists []string
	Lists(asked{calls: &lists}, root, "calc.go \n#x\n")

	if want := []string{root + "|gen/*\n!gen/keep.go\n\nmain.go\n"}; !slices.Equal(listed, want) {
		t.Errorf("Listed asked %q, want %q", listed, want)
	}
	if want := []string{root + "|calc.go \n#x\n"}; !slices.Equal(lists, want) {
		t.Errorf("Lists asked %q, want %q", lists, want)
	}
}
