package bracket

import (
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/gittest"
)

// AtHead asks git whether content is a file's content in HEAD (#1575): the
// index does not count, and a file HEAD lacks, a repo with no commit or a
// dir that is no repo is never equal.
func TestAtHeadComparesWithHeadByGit(t *testing.T) {
	head := "package a\n"
	staged := gittest.Repo(t, map[string]string{"a.go": head})
	gittest.Write(t, staged, map[string]string{"a.go": "package a\n\nvar x = 1\n"})
	gittest.GitIn(t, staged, "add", "a.go")

	unborn := t.TempDir()
	gittest.GitIn(t, unborn, "init", "-q")
	gittest.Write(t, unborn, map[string]string{"a.go": head})

	for _, c := range []struct {
		name, root, file, content string
		want                      bool
	}{
		{"HEAD's content", gittest.Repo(t, map[string]string{"a.go": head}), "a.go", head, true},
		{"HEAD's content in a dir", gittest.Repo(t, map[string]string{"d/a.go": head}), "d/a.go", head, true},
		{"other content", gittest.Repo(t, map[string]string{"a.go": head}), "a.go", "package b\n", false},
		{"HEAD's content beside a staged other", staged, "a.go", head, true},
		{"the staged content", staged, "a.go", "package a\n\nvar x = 1\n", false},
		{"new since HEAD", gittest.Repo(t, map[string]string{"a.go": head}), "b.go", head, false},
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
	root := gittest.Repo(t, map[string]string{"a.go": "package a\n"})
	t.Setenv("PATH", "")

	if git.AtHead(root, "a.go", []byte("package a\n")) {
		t.Error("AtHead = true without git, want false")
	}
}
