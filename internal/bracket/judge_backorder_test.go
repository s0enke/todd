package bracket

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
)

// Every file that differs from the last green counts, not the last one
// listed: a code file before a non-code one still differs (#1493).
func TestJudgeTreePutsBackWhenACodeFileDiffersBeforeADoc(t *testing.T) {
	last := record{files: map[string]string{"a.go": "green", "a_test.go": "green"}, changed: []string{"a.go", "z.md"}}
	check := &treeCheck{}
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a_test.go"), []byte("green"), 0o644); err != nil {
		t.Fatal(err)
	}

	got := JudgeTree(git.Adapter{}, onGreen, last, root, fixture.IsGo, tree(map[string]string{"a.go": "red", "a_test.go": "red"}), check.check)

	if cause(got) != "bash-put-back" {
		t.Errorf("JudgeTree = %q, want a put-back: a.go differs from the last green", got)
	}
}
