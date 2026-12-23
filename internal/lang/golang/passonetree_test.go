package golang

import (
	"bytes"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// MutationFiles ships the helper's source for the copy of the tree (#1740)
// beside the others, and the run compiles it with them.
func TestPassOneFilesTree(t *testing.T) {
	p := Go{}.PassOneFor(lang.PassOneRun{}).(passOne)
	argv, _ := p.Mutation("calc", nil)

	if len(passOneTree) == 0 || !bytes.Equal(p.MutationFiles("calc", nil)[".todd-passone/tree.go"], passOneTree) {
		t.Error("tree.go is not the embedded helper source")
	}
	if !slices.Contains(argv, "./.todd-passone/tree.go") {
		t.Errorf("argv %q; want tree.go in it", argv)
	}
}
