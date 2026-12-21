package bracket

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/vcs"
)

// A deletion back to the last green does not make up for another path the
// call changed, before or after it in the call's list (#1493, roborev 1501).
func TestJudgeTreeChecksADeletionBesideAChangedFile(t *testing.T) {
	for name, changes := range map[string][]vcs.Change{
		"deletion last":  {{Path: "calc.go", Status: vcs.Modified}, {Path: "b_test.go", Status: vcs.Deleted}},
		"deletion first": {{Path: "b_test.go", Status: vcs.Deleted}, {Path: "calc.go", Status: vcs.Modified}},
	} {
		t.Run(name, func(t *testing.T) {
			last := record{files: map[string]string{"a_test.go": "green", "calc.go": "green"}}
			root := t.TempDir()
			if err := os.WriteFile(filepath.Join(root, "calc.go"), []byte("new"), 0o644); err != nil {
				t.Fatal(err)
			}
			check := &treeCheck{cause: "over-implemented", reason: "calc.go is untested"}

			got := JudgeTree(git.Adapter{}, vcs.Call{Before: "t1", After: "t2", Changes: changes}, last, root, fixture.IsGo, tree(map[string]string{"a_test.go": "green", "b_test.go": "red", "calc.go": "green"}), check.check)

			if cause(got) != "bash-put-back" {
				t.Errorf("JudgeTree = %q, want a put-back: calc.go differs from the last green", got)
			}
		})
	}
}
