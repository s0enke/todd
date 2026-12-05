package refactor

import (
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// lastGreen judges the test edit of file to content that ends a removal on
// a tree that doesn't build (#1026) against the last green, as spec #999
// says, not against the tree before the edit.
func lastGreen(l lang.Language, c runner.Config, root, file, content string) judge.Verdict {
	return judge.Allowed("refactor", judge.State{Result: lang.Green})
}
