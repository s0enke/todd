package mutation

import (
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/savedby"
)

// logHit logs that store gave one answer (#698), whose it is (#2084), and
// fields, which name the answer.
func logHit(c runner.Config, store string, whose savedby.Clone, fields ...any) {
	c.LogLine("store hit", append(append([]any{"store", store}, fields...), savedby.Counted(whose)...)...)
}
