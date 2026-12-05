package check

import (
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// removalSoFar is after with the facts of the removal since the last
// green, the edit of file to content included (#1003).
func removalSoFar(l lang.Language, c runner.Config, root, file, content string, after judge.State) judge.State {
	return after
}
