package base

import (
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/vcs"
)

// VCS is the VCS port of base's git questions, until rf inject passes it
// as a parameter (interim, #1668).
var VCS vcs.VCS = git.Adapter{}

// UpstreamMoved is the upstream base now, and the files upstream delivered
// when it moved from r's (#1254): those git changed between the two bases
// whose content on disk is the new base's blob, by git's object ids, named
// from root as the record's are. One gone from both counts too, and a
// rename is both names. None without a repo, an upstream or r's base. Git
// runs once for the diff and once to hash the files on disk.
func (r Record) UpstreamMoved(vcs vcs.VCS, root string) (string, []string) {
	now, from := vcs.UpstreamBase(root), r.Base
	files := vcs.Delivered(root, from, now)
	return now, files
}
