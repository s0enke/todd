package git

import (
	"maps"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// IgnoredBy asks git which files under root the exclude file excludeFrom
// matches, wherever that file is: tracked and untracked ones, gitignored
// ones too, by slash path relative to root. A .toddignore in root does not
// count; without git: none.
func TestIgnoredByMatchesTheGivenExcludeFile(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		".gitignore":    "*.log\n",
		".toddignore":   "calc.go\n",
		"notes/old.md":  "tracked\n",
		"calc.go":       "package calc\n",
		"sub/keep.go":   "package sub\n",
		"sub/notes.md":  "tracked\n",
		"other/note.md": "tracked\n",
	})
	fixture.WriteFile(t, filepath.Join(root, "notes/new.md"), "untracked\n")
	fixture.WriteFile(t, filepath.Join(root, "run.log"), "gitignored\n")
	exclude := filepath.Join(t.TempDir(), "exclude")
	fixture.WriteFile(t, exclude, "*.md\n*.log\n")

	if got, want := ignoredBy(root, exclude), map[string]bool{"notes/old.md": true, "notes/new.md": true, "sub/notes.md": true, "other/note.md": true, "run.log": true}; !maps.Equal(got, want) {
		t.Errorf("IgnoredBy = %v, want %v", got, want)
	}
	if got, want := ignoredBy(filepath.Join(root, "sub"), exclude), map[string]bool{"notes.md": true}; !maps.Equal(got, want) {
		t.Errorf("IgnoredBy in sub = %v, want %v", got, want)
	}
	if got := ignoredBy(t.TempDir(), exclude); len(got) != 0 {
		t.Errorf("without git: got %v, want none", got)
	}
}
