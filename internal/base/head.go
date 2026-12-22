package base

import (
	"maps"
	"slices"
	"unicode/utf8"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/vcs"
)

// VCS is the VCS port of base's git questions, until rf inject passes it
// as a parameter (interim, #1668).
var VCS vcs.VCS = git.Adapter{}

// maxKept is the largest content of a file that is no code the record
// keeps (#1624); above it the record keeps only the hash.
const maxKept = 1 << 20

// atHead is r with the commit of root's HEAD as its Head, and with the
// content of each file of files (path -> content) that r lists only the
// hash of and whose blob at that commit is another, up to maxKept bytes
// and valid UTF-8 (#1624, roborev 2077): so the record gives the last
// green's content where git can't. The record's JSON changes any other
// byte, so other content stays hash-only. OffHead marks what it keeps:
// Record.File gives none of it through a link (roborev 2122). Without a
// commit no blob is HEAD's, so each such file is kept.
func atHead(vcs vcs.VCS, root string, r Record, files map[string]string) Record {
	r.Head = vcs.Head(root)
	var names []string
	for _, f := range slices.Sorted(maps.Keys(files)) {
		h, listed := r.Files[f]
		if _, kept := r.Contents[h]; listed && !kept && len(files[f]) <= maxKept && utf8.ValidString(files[f]) {
			names = append(names, f)
		}
	}
	at := vcs.Blobs(root, r.Head, names)
	for _, f := range names {
		if b, ok := at[f]; !ok || b != files[f] {
			r.Contents[r.Files[f]] = files[f]
			if !slices.Contains(r.OffHead, r.Files[f]) {
				r.OffHead = append(r.OffHead, r.Files[f])
			}
		}
	}
	return r
}
