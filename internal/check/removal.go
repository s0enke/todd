package check

import (
	"crypto/sha256"
	"encoding/hex"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// removal is after with the facts of a removal (#1000) for the edit of
// file from old to new, from the last green's map m: it only deletes, by
// l's tokens, and the units that ran a line it deleted. An adapter without
// a lang.Deleter, an edit that does more, or a map of another version of
// the file gives none, so the verdict is as before.
func removal(l lang.Language, m covcache.Cache, file string, old, new []byte, after judge.State) judge.State {
	d, ok := l.(lang.Deleter)
	if !ok {
		return after
	}
	lines, ok := d.Deleted(old, new)
	sum := sha256.Sum256(old)
	if !ok || m.Tree.Files[file] != hex.EncodeToString(sum[:]) {
		return after
	}
	after.Deletion = true
	after.RanDeleted = covcache.RanLines(m.Map.Units, file, lines)
	return after
}
