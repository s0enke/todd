package covcache

import (
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// A declaration compares by its identity, not by its kind or lines: one a
// stored map has from before #1441 (no kind, no lines) is the same as its
// source now at other lines, so the merge leaves the map warm.
func TestDeclsCompareByIdentity(t *testing.T) {
	stored := []lang.Decl{{Source: "const c = 1", Removable: true, Addable: true}}
	now := []lang.Decl{{Source: "const c = 1", Removable: true, Addable: true, Kind: "const", Lines: [2]int{7, 7}}}

	if !staleness.RemovedOnly(stored, now) {
		t.Error("removedOnly: the same const at other lines counts as new")
	}
	if !covermap.AddedOnly(stored, now, false, nil) {
		t.Error("addedOnly: the same const at other lines counts as changed")
	}
}
