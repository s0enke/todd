package bracket

import (
	"testing"

	"github.com/s0enke/todd/internal/git"
)

// AtHead asks git whether content is a file's content in HEAD (#1575): the
// index does not count, and a file HEAD lacks, a repo with no commit or a
// dir that is no repo is never equal.
func TestAtHeadComparesWithHeadByGit(t *testing.T) {
	head := "package a\n"
	staged := repo(t, map[string]string{"a.go": head})
	write(t, staged, map[string]string{"a.go": "package a\n\nvar x = 1\n"})
	gitIn(t, staged, "add", "a.go")

	unborn := t.TempDir()
	gitIn(t, unborn, "init", "-q")
	write(t, unborn, map[string]string{"a.go": head})

	for _, c := range []struct {
		name, root, file, content string
		want                      bool
	}{
		{"HEAD's content", repo(t, map[string]string{"a.go": head}), "a.go", head, true},
		{"HEAD's content in a dir", repo(t, map[string]string{"d/a.go": head}), "d/a.go", head, true},
		{"other content", repo(t, map[string]string{"a.go": head}), "a.go", "package b\n", false},
		{"HEAD's content beside a staged other", staged, "a.go", head, true},
		{"the staged content", staged, "a.go", "package a\n\nvar x = 1\n", false},
		{"new since HEAD", repo(t, map[string]string{"a.go": head}), "b.go", head, false},
		{"no commit", unborn, "a.go", head, false},
		{"no repo", t.TempDir(), "a.go", head, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := git.AtHead(c.root, c.file, []byte(c.content)); got != c.want {
				t.Errorf("AtHead = %v, want %v", got, c.want)
			}
		})
	}
}

// Without git nothing is known equal: no answer is never an allow (#1575).
func TestAtHeadWithoutGitIsNotEqual(t *testing.T) {
	root := repo(t, map[string]string{"a.go": "package a\n"})
	t.Setenv("PATH", "")

	if git.AtHead(root, "a.go", []byte("package a\n")) {
		t.Error("AtHead = true without git, want false")
	}
}
