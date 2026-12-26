package base

import (
	"github.com/s0enke/todd/internal/vcs"
)

// UpstreamMoved is the upstream base now, and the files upstream delivered
// when it moved from r's (#1254): those that differ between the two bases
// and are on disk as the new base has them (Delivered), named from root as
// the record's are. One gone from both counts too, and a rename is both
// names. None without a repo, an upstream or r's base.
func (r Record) UpstreamMoved(vcs vcs.VCS, root string) (string, []string) {
	now, from := vcs.UpstreamBase(root), r.Base
	files := vcs.Delivered(root, from, now)
	return now, files
}
