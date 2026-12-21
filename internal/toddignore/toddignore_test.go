package toddignore

import (
	"maps"
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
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

	if got, want := Listed(git.Adapter{}, root), map[string]bool{"notes/old.md": true, "notes/new.md": true, "run.log": true}; !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if got := Listed(git.Adapter{}, fixture.Committed(t, map[string]string{"calc.go": "package calc\n"})); len(got) != 0 {
		t.Errorf("without .toddignore: got %v, want none", got)
	}
	if got := Listed(git.Adapter{}, t.TempDir()); len(got) != 0 {
		t.Errorf("without git: got %v, want none", got)
	}
}

// Listed and Lists match .toddignore as git's --exclude-from does, not pattern
// by pattern (#1085): a trailing space is trimmed, a # line is a comment, a
// blank line matches nothing, and a dir/* with a later !dir/keep re-includes
// keep.
func TestListedGitignoreSyntax(t *testing.T) {
	content := "calc.go \n#x\ngen/*\n!gen/keep.go\n\n"
	root := fixture.Committed(t, map[string]string{
		".toddignore": content,
		"calc.go":     "p\n",
		"#x":          "p\n",
		"gen/a.go":    "p\n",
		"gen/keep.go": "p\n",
		"main.go":     "p\n",
	})
	want := map[string]bool{"calc.go": true, "gen/a.go": true}
	if got := Listed(git.Adapter{}, root); !maps.Equal(got, want) {
		t.Errorf("Listed = %v, want %v", got, want)
	}
	if got := Lists(git.Adapter{}, root, content); !maps.Equal(got, want) {
		t.Errorf("Lists = %v, want %v", got, want)
	}
}

// Lists writes content to a temp file to match it; if it cannot make one it
// lists nothing (#1085).
func TestListsBadTempdir(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.go": "p\n"})
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "does-not-exist"))
	if got := Lists(git.Adapter{}, root, "calc.go\n"); len(got) != 0 {
		t.Errorf("with no temp dir: got %v, want none", got)
	}
}

// Lists removes the temp file it writes.
func TestListsCleansUp(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.go": "p\n"})
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	Lists(git.Adapter{}, root, "calc.go\n")
	if entries, _ := os.ReadDir(tmp); len(entries) != 0 {
		t.Errorf("Lists left %d temp entries behind", len(entries))
	}
}
