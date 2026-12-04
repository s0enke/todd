package testedit

import (
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// OldTestsKeptIn is OldTestsKept with c, which lists what the package's
// tests link before the edit (#985).
func OldTestsKeptIn(l lang.Language, c runner.Config, root, file, content string) (kept bool, problem string) {
	return false, ""
}
