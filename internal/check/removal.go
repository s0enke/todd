package check

import (
	"crypto/sha256"
	"encoding/hex"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// removal is after with the facts of a removal (#1000) for the edit of
// file from old to new, from the last green's map m: it only deletes, by
// l's tokens, and the units that ran a line it deleted. An adapter without
// a lang.Deleter or a map of another version of the file judges nothing,
// so the verdict is as before (#1002); an edit that does more is judged no
// deletion.
func removal(l lang.Language, m covcache.Cache, file string, old, new []byte, after judge.State) judge.State {
	d, ok := l.(lang.Deleter)
	sum := sha256.Sum256(old)
	if !ok {
		return after
	}
	if m.Tree.Files[file] != hex.EncodeToString(sum[:]) { // the deny says so (#1297)
		after.RemovalStale = file
		return after
	}
	after.RemovalJudged = true
	lines, ok := d.Deleted(old, new)
	if !ok {
		return after
	}
	after.Deletion = true
	after.RanDeleted = covermap.RanLines(m.Map.Units, file, lines)
	return after
}
