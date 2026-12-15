package golang

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// The pass-one helper names the file it writes its progress lines to
// (#1344), so todd logs them after the run, whether it ended or was cut off.
func TestPassOneProgressFile(t *testing.T) {
	h, ok := Go{}.PassOneFor(lang.PassOneRun{}).(interface{ ProgressFile() string })

	if !ok || h.ProgressFile() != ".todd-passone/progress.jsonl" {
		t.Errorf("helper %v names no progress file .todd-passone/progress.jsonl", ok)
	}
}
