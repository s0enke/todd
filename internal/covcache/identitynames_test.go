package covcache

import (
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// The names that a declaration declares are in its source, so its identity
// leaves them out (#2231): a declaration that a stored map has without names
// is the same as its source now.
func TestDeclsCompareWithoutNames(t *testing.T) {
	stored := []lang.Decl{{Source: "const c = 1", Removable: true, Addable: true}}
	now := []lang.Decl{{Source: "const c = 1", Removable: true, Addable: true, Names: "c"}}

	if !staleness.RemovedOnly(stored, now) {
		t.Error("removedOnly: the same const with its name counts as new")
	}
	if !covermap.AddedOnly(stored, now, false, nil) {
		t.Error("addedOnly: the same const with its name counts as changed")
	}
}
