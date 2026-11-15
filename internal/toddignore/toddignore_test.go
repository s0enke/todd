package toddignore

import (
	"maps"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// Listed are the files .toddignore lists, as git matches them: tracked and
// untracked, gitignored ones too (Q78). Without .toddignore or git: none.
func TestListed(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		".gitignore":   "*.log\n",
		".toddignore":  "notes/\n*.log\n",
		"notes/old.md": "tracked\n",
		"calc.go":      "package calc\n",
	})
	fixture.WriteFile(t, filepath.Join(root, "notes/new.md"), "untracked\n")
	fixture.WriteFile(t, filepath.Join(root, "run.log"), "gitignored\n")
	fixture.WriteFile(t, filepath.Join(root, "new.go"), "package calc\n")

	if got, want := Listed(root), map[string]bool{"notes/old.md": true, "notes/new.md": true, "run.log": true}; !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if got := Listed(fixture.Committed(t, map[string]string{"calc.go": "package calc\n"})); len(got) != 0 {
		t.Errorf("without .toddignore: got %v, want none", got)
	}
	if got := Listed(t.TempDir()); len(got) != 0 {
		t.Errorf("without git: got %v, want none", got)
	}
}
