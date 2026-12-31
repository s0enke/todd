package golang

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// The pass-one helper still names the file of its progress lines (#1344). It
// writes no such file since they are stream events (#1807); #1812 removes the
// method and this test.
func TestPassOneProgressFile(t *testing.T) {
	h, ok := Go{}.PassOneFor(lang.PassOneRun{}).(interface{ ProgressFile() string })

	if !ok || h.ProgressFile() != ".todd-passone/progress.jsonl" {
		t.Errorf("helper %v names no progress file .todd-passone/progress.jsonl", ok)
	}
}
