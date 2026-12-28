package golang

import (
	"time"

	"github.com/s0enke/todd/internal/lang"
)

var _ lang.UnseenBuilder = Go{}

// UnitsOfUnseen is Units of a tree that todd has not run: a marker file tells
// the helper to build every package first (#2059).
func (g Go) UnitsOfUnseen(limit time.Duration, only []lang.Unit) *lang.Analysis {
	a := g.Units(limit, only)
	a.Files[".todd-units/unseen"] = nil
	return a
}
